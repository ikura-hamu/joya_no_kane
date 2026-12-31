package main

import (
	"fmt"
	"io"
	"log"
	"math/rand"
	"os"
	"runtime"
	"strings"
	"time"

	traqwriter "github.com/ras0q/traq-writer"
	"github.com/robfig/cron/v3"
)

const BELL_TIMERS = 108

var randSeed *rand.Rand

var jst, _ = time.LoadLocation("Asia/Tokyo")

func main() {
	randSeed = rand.New(rand.NewSource(time.Now().UnixNano()))

	c := cron.New(cron.WithLocation(jst))

	target := os.Getenv("TARGET")
	switch target {
	case "traq":
		w = traqwriter.NewTraqWebhookWriter(
			os.Getenv("TRAQ_WEBHOOK_ID"),
			os.Getenv("TRAQ_WEBHOOK_SECRET"),
			traqwriter.DefaultHTTPOrigin,
		)
		log.Println("Writing to traQ")
		_, err := w.Write([]byte(":bell: 起動\n"))
		if err != nil {
			panic(err)
		}
	default:
		w = os.Stdout
		log.Println("No TARGET specified, writing to stdout")
	}

	lastBellTime := parseLastBellTime(os.Getenv("LAST_BELL_TIME"))
	cronTime := lastBellTime
	for i := BELL_TIMERS; i > 0; i-- {
		// 01/02 03:04:05PM '06 -0700
		t := cronTime.Format("04 15 02 01 *")
		log.Println(t)
		_, err := c.AddFunc(t, postMessage(i))
		if err != nil {
			panic(err)
		}
		cronTime = cronTime.Add(-time.Minute)
	}

	_, err := c.AddFunc("00 22 31 12 *", func() {
		_, err := fmt.Fprintf(w, "# %d 除夜の鐘\n", time.Now().Year())
		if err != nil {
			log.Println(err)
		}
	})
	if err != nil {
		panic(err)
	}

	if err := registerUUIDJumbo(c, w, lastBellTime); err != nil {
		panic(err)
	}

	c.Start()

	runtime.Goexit()
}

func parseLastBellTime(s string) time.Time {
	nextYear := time.Now().Year() + 1
	newYearTime := time.Date(nextYear, time.January, 1, 0, 0, 0, 0, jst)

	t, err := time.Parse(time.DateTime, s)
	if err != nil {
		log.Printf("failed to parse time %q: %v", s, err)
		log.Printf("use default time: %v", newYearTime)

		return newYearTime
	}

	return t
}

var w io.Writer

var messages = []string{
	":bell::bell::bell:",
	strings.Repeat(":bell:", 100),
	":no_bell.large:",
	":bellhop.large:", //🛎
	":bell.ex-large.wiggle:",
	":joshua_bell.large:",
	":Weepinbell.large:",
	":bell_pepper.large:",
	":bellman-ford_beruman_fo-do.large:",
	`:null::null::null::null::bell::null::null::null::null:
:null::null::bell::bell::bell::bell::bell::null::null:
:null::bell::bell::bell::bell::bell::bell::bell::null:
:null::bell::bell::bell::bell::bell::bell::bell::null:
:null::bell::bell::bell::bell::bell::bell::bell::null:
:null::bell::bell::bell::bell::bell::bell::bell::null:
:null::bell::bell::bell::bell::bell::bell::bell::null:
:null::bell::bell::bell::bell::bell::bell::bell::null:
:bell::bell::bell::bell::bell::bell::bell::bell::bell:
:null::null::null::null::bell::null::null::null::null:
`,
	":ka-n_zubora.large:",
	":gooon-nya.large:",
	":410_gone.large:",
}

func postMessage(count int) func() {
	return func() {
		message := ":bell.large:"
		id := randSeed.Intn(100)
		if id < len(messages) {
			message = messages[id]
		}
		message = fmt.Sprintf("%s (%d / %d)\n", message, count, BELL_TIMERS)

		_, err := w.Write([]byte(message))
		if err != nil {
			log.Println(err)
		}
	}
}
