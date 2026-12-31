package main

import (
	"fmt"
	"io"
	"log"
	"strings"
	"sync"
	"time"
	"uuid"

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

func (u *uuidJumbo) ensureGenerated() (full string, hex string) {
	u.mu.Lock()
	defer u.mu.Unlock()

	if u.full == "" {
		id := uuid.NewV4().String()
		u.full = id
		u.hex = strings.ReplaceAll(id, "-", "")
	}
	return u.full, u.hex
}

func (u *uuidJumbo) postRegulation(w io.Writer, startTime time.Time) func() {
	return func() {
		msg := fmt.Sprintf(
			"# %d 年末 UUID ジャンボ\n\n"+
				"参加者は好きな UUID v4 を1つ生成して、 %s までにこのチャンネルに投稿してください。\n"+
				"%s から UUID v4 を1つ生成し、1分ごとにハイフンを除いた1文字（全%d文字）ずつ公開します。\n"+
				"UUID が一致した人が一等、賞金として 5000 兆円を得ます！他の賞や前後賞はありません。\n",
			startTime.Year(),
			startTime.Format("15:04"),
			startTime.Format("15:04"),
			UUID_HEX_LEN,
		)
		if _, err := w.Write([]byte(msg)); err != nil {
			log.Println(err)
		}
	}
}

func (u *uuidJumbo) postChar(w io.Writer, index int) func() {
	return func() {
		full, hex := u.ensureGenerated()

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
