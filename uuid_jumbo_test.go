package main

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/robfig/cron/v3"
)

var uuidv4Regexp = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

func TestGenerateUUIDv4(t *testing.T) {
	id1, err := generateUUIDv4()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !uuidv4Regexp.MatchString(id1) {
		t.Fatalf("invalid UUID v4 format: %q", id1)
	}

	id2, err := generateUUIDv4()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if id1 == id2 {
		t.Fatalf("expected unique UUIDs, got duplicate: %q", id1)
	}
}

func TestUUIDJumboFlow(t *testing.T) {
	jumbo := newUUIDJumbo()
	var buf bytes.Buffer

	startTime := time.Date(2026, time.December, 31, 21, 30, 0, 0, jst)
	jumbo.postRegulation(&buf, startTime)()
	regOutput := buf.String()
	if !strings.Contains(regOutput, "2026 年末UUIDジャンボ") {
		t.Fatalf("regulation missing title: %q", regOutput)
	}
	if !strings.Contains(regOutput, "21:30") {
		t.Fatalf("regulation missing start time: %q", regOutput)
	}
	if jumbo.full != "" {
		t.Fatalf("expected UUID not to be generated before start time, got %q", jumbo.full)
	}

	buf.Reset()
	for i := range UUID_HEX_LEN {
		jumbo.postChar(&buf, i)()
	}

	if !uuidv4Regexp.MatchString(jumbo.full) {
		t.Fatalf("invalid generated UUID v4: %q", jumbo.full)
	}

	output := buf.String()
	lines := strings.Split(strings.TrimSpace(output), "\n")
	if len(lines) != UUID_HEX_LEN+1 {
		t.Fatalf("expected %d lines (32 chars + full reveal), got %d:\n%s", UUID_HEX_LEN+1, len(lines), output)
	}

	expectedHex := strings.ReplaceAll(jumbo.full, "-", "")
	for i := range UUID_HEX_LEN {
		want := fmt.Sprintf("%d文字目: `%c`", i+1, expectedHex[i])
		if lines[i] != want {
			t.Fatalf("line %d mismatch: got %q, want %q", i, lines[i], want)
		}
	}

	reveal := lines[UUID_HEX_LEN]
	if !strings.Contains(reveal, jumbo.full) {
		t.Fatalf("final line %q does not contain full UUID %q", reveal, jumbo.full)
	}
}

func TestRegisterUUIDJumboSchedule(t *testing.T) {
	c := cron.New(cron.WithLocation(jst))
	var buf bytes.Buffer

	lastBellTime := time.Date(2027, time.January, 1, 0, 0, 0, 0, jst)
	if err := registerUUIDJumbo(c, &buf, lastBellTime); err != nil {
		t.Fatalf("registerUUIDJumbo failed: %v", err)
	}

	entries := c.Entries()
	wantEntries := 1 + UUID_HEX_LEN // regulation + 32 chars
	if len(entries) != wantEntries {
		t.Fatalf("expected %d cron entries, got %d", wantEntries, len(entries))
	}

	ref := time.Date(2026, time.December, 31, 0, 0, 0, 0, jst)

	// Regulation: 3 hours before lastBellTime (21:00 JST)
	wantReg := time.Date(2026, time.December, 31, 21, 0, 0, 0, jst)
	if got := entries[0].Schedule.Next(ref); !got.Equal(wantReg) {
		t.Fatalf("regulation time mismatch: got %v, want %v", got, wantReg)
	}

	// First char: 2.5 hours before lastBellTime (21:30 JST)
	wantStart := time.Date(2026, time.December, 31, 21, 30, 0, 0, jst)
	if got := entries[1].Schedule.Next(ref); !got.Equal(wantStart) {
		t.Fatalf("first char time mismatch: got %v, want %v", got, wantStart)
	}

	// Last char (32nd): 22:01 JST
	wantEnd := wantStart.Add(31 * time.Minute)
	if got := entries[len(entries)-1].Schedule.Next(ref); !got.Equal(wantEnd) {
		t.Fatalf("last char time mismatch: got %v, want %v", got, wantEnd)
	}
}
