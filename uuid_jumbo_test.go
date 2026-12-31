package main

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/robfig/cron/v3"
)

func TestUUIDJumbo(t *testing.T) {
	jumbo := newUUIDJumbo()
	var buf bytes.Buffer

	for i := range UUID_HEX_LEN {
		jumbo.postChar(&buf, i)()
	}

	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	if len(lines) != UUID_HEX_LEN+1 {
		t.Fatalf("expected %d lines, got %d", UUID_HEX_LEN+1, len(lines))
	}
	if !strings.Contains(lines[UUID_HEX_LEN], jumbo.full) {
		t.Fatalf("final line %q does not contain full UUID %q", lines[UUID_HEX_LEN], jumbo.full)
	}

	c := cron.New(cron.WithLocation(jst))
	lastBellTime := time.Date(2027, time.January, 1, 0, 0, 0, 0, jst)
	if err := registerUUIDJumbo(c, &buf, lastBellTime); err != nil {
		t.Fatalf("registerUUIDJumbo failed: %v", err)
	}
	if got := len(c.Entries()); got != 1+UUID_HEX_LEN {
		t.Fatalf("expected %d entries, got %d", 1+UUID_HEX_LEN, got)
	}
}
