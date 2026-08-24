package window_test

import (
	"testing"
	"time"

	"task226-qcrule/internal/window"
)

func TestDailyAndSliding(t *testing.T) {
	loc := time.FixedZone("UTC+8", 8*60*60)
	in := time.Date(2026, 8, 25, 13, 45, 0, 0, loc)
	start, end := window.Daily(in)
	if start.Hour() != 0 || end.Sub(start) != 24*time.Hour {
		t.Fatalf("unexpected daily window: %v - %v", start, end)
	}
	slideStart, slideEnd := window.Sliding(in, 2*time.Hour)
	if !slideStart.Equal(in.Add(-2*time.Hour)) || !slideEnd.Equal(in) {
		t.Fatalf("unexpected sliding window: %v - %v", slideStart, slideEnd)
	}
}

func TestContainsAndOverlapBoundaries(t *testing.T) {
	start := time.Unix(100, 0)
	end := time.Unix(200, 0)
	if !window.Contains(start, start, end) || window.Contains(end, start, end) {
		t.Fatal("window should be half-open")
	}
	if !window.Overlaps(start, end, time.Unix(150, 0), time.Unix(250, 0)) {
		t.Fatal("expected overlapping windows")
	}
	if window.Overlaps(start, end, end, time.Unix(250, 0)) {
		t.Fatal("touching windows must not overlap")
	}
}

func TestValid(t *testing.T) {
	now := time.Now()
	if !window.Valid(now, now.Add(time.Second)) {
		t.Fatal("expected forward window to be valid")
	}
	if window.Valid(now, now) || window.Valid(now, now.Add(-time.Second)) {
		t.Fatal("expected empty and reverse windows to be invalid")
	}
}
