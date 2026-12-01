package overlay

import (
	"testing"
	"time"
)

func TestPrecisionReminderCycle(t *testing.T) {
	var cycle precisionReminder
	now := time.Unix(100, 0)
	for _, sample := range []struct {
		seconds int
		visible bool
		advance time.Duration
		warn    bool
	}{
		{30, true, 0, false},
		{20, true, 200 * time.Millisecond, true},
		{0, false, 5 * time.Second, false},
		{19, true, 0, false},
		{22, true, 200 * time.Millisecond, false},
		{19, true, 200 * time.Millisecond, false},
		{51, true, 200 * time.Millisecond, false},
		{18, true, 200 * time.Millisecond, true},
		{0, true, 200 * time.Millisecond, false},
		{17, true, 200 * time.Millisecond, false},
		{0, true, 200 * time.Millisecond, false},
		{0, true, time.Second, false},
		{19, true, 200 * time.Millisecond, true},
	} {
		now = now.Add(sample.advance)
		if got := cycle.update(sample.seconds, sample.visible, now); got != sample.warn {
			t.Fatalf("at %v (%ds, visible=%v): warning=%v, want %v", now, sample.seconds, sample.visible, got, sample.warn)
		}
	}
}
