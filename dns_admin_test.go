package main

import (
	"strings"
	"testing"
	"time"
)

func TestTxtForDeadlineMakesCourseStateVisible(t *testing.T) {
	deadline := time.Date(2026, time.March, 9, 12, 0, 0, 0, time.FixedZone("CST", 8*60*60))
	got := txtForDeadline("Go APIs", deadline)
	want := "course=Go-APIs;deadline=2026-03-09"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	if strings.Contains(got, "T12") {
		t.Fatal("course records should publish the learner-facing date")
	}
}
