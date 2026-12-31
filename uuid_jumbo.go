package main

import (
	crand "crypto/rand"
	"fmt"
	"io"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/robfig/cron/v3"
)

const (
	UUID_JUMBO_REGULATION_OFFSET = 3 * time.Hour
	UUID_JUMBO_START_OFFSET      = 150 * time.Minute // 2時間半前
	UUID_HEX_LEN                 = 32
)

type uuidJumbo struct {
	mu   sync.Mutex
	full string
	hex  string
}

func newUUIDJumbo() *uuidJumbo {
	return &uuidJumbo{}
}

func (u *uuidJumbo) ensureGenerated() (full string, hex string, err error) {
	u.mu.Lock()
	defer u.mu.Unlock()

	if u.full == "" {
		id, err := generateUUIDv4()
		if err != nil {
			return "", "", err
		}
		u.full = id
		u.hex = strings.ReplaceAll(id, "-", "")
	}
	return u.full, u.hex, nil
}

func (u *uuidJumbo) postRegulation(w io.Writer, startTime time.Time) func() {
	return func() {
		msg := fmt.Sprintf(
			"# %d 年末UUIDジャンボ\n\n"+
				"参加者は好きな UUID v4 を1つ選んでください！\n"+
				"%s から UUID v4 を1つ生成し、1分ごとにハイフンを除いた1文字（全%d文字）ずつ公開します。\n"+
				"全%d文字の公開後、UUID 全体を公開します。\n"+
				"すべて一致した人が当たりです！\n",
			startTime.Year(),
			startTime.Format("15:04"),
			UUID_HEX_LEN,
			UUID_HEX_LEN,
		)
		if _, err := w.Write([]byte(msg)); err != nil {
			log.Println(err)
		}
	}
}

func (u *uuidJumbo) postChar(w io.Writer, index int) func() {
	return func() {
		full, hex, err := u.ensureGenerated()
		if err != nil {
			log.Printf("failed to generate uuid: %v", err)
			return
		}

		msg := fmt.Sprintf("%d文字目: `%c`\n", index+1, hex[index])
		if _, err := w.Write([]byte(msg)); err != nil {
			log.Println(err)
		}

		if index == UUID_HEX_LEN-1 {
			revealMsg := fmt.Sprintf("全%d文字公開完了！今年のUUIDは `%s` でした！\n", UUID_HEX_LEN, full)
			if _, err := w.Write([]byte(revealMsg)); err != nil {
				log.Println(err)
			}
		}
	}
}

func registerUUIDJumbo(c *cron.Cron, w io.Writer, lastBellTime time.Time) error {
	jumbo := newUUIDJumbo()

	regulationTime := lastBellTime.Add(-UUID_JUMBO_REGULATION_OFFSET)
	startTime := lastBellTime.Add(-UUID_JUMBO_START_OFFSET)

	regSpec := regulationTime.Format("04 15 02 01 *")
	log.Printf("uuid jumbo regulation: %s", regSpec)
	if _, err := c.AddFunc(regSpec, jumbo.postRegulation(w, startTime)); err != nil {
		return err
	}

	for i := range UUID_HEX_LEN {
		spec := startTime.Add(time.Duration(i) * time.Minute).Format("04 15 02 01 *")
		log.Printf("uuid jumbo char %d/%d: %s", i+1, UUID_HEX_LEN, spec)
		if _, err := c.AddFunc(spec, jumbo.postChar(w, i)); err != nil {
			return err
		}
	}

	return nil
}

func generateUUIDv4() (string, error) {
	var b [16]byte
	if _, err := crand.Read(b[:]); err != nil {
		return "", err
	}
	b[6] = (b[6] & 0x0f) | 0x40 // version 4
	b[8] = (b[8] & 0x3f) | 0x80 // variant RFC 4122
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		b[0:4], b[4:6], b[6:8], b[8:10], b[10:16]), nil
}
