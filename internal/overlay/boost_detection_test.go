package overlay

import (
	"testing"
	"time"
)

func TestBoostSampleKeepsTimeDuringBriefMiss(t *testing.T) {
	now := time.Unix(100, 0)
	var sample boostSample
	if got := sample.update(6, now); got != 6 {
		t.Fatalf("first sample: %d", got)
	}
	if got := sample.update(0, now.Add(400*time.Millisecond)); got != 6 {
		t.Fatalf("brief miss: %d", got)
	}
	if got := sample.update(0, now.Add(800*time.Millisecond)); got != 0 {
		t.Fatalf("expired detection: %d", got)
	}
	if got := sample.update(15, now.Add(time.Second)); got != 15 {
		t.Fatalf("new sample: %d", got)
	}
}
