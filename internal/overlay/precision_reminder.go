package overlay

import "time"

const precisionWarningSeconds = 20

type precisionReminder struct {
	lowest       int
	warned       bool
	missingSince time.Time
}

// update срабатывает один раз за бафф. Потеря фокуса и короткий сбой распознавания
// не сбрасывают предупреждение, а заметный скачок таймера означает продление.
func (r *precisionReminder) update(seconds int, observed bool, now time.Time) bool {
	if !observed {
		r.missingSince = time.Time{}
		return false
	}
	if seconds == 0 {
		if r.missingSince.IsZero() {
			r.missingSince = now
		} else if now.Sub(r.missingSince) >= time.Second {
			*r = precisionReminder{}
		}
		return false
	}
	r.missingSince = time.Time{}
	if r.lowest == 0 || (seconds > precisionWarningSeconds && seconds-r.lowest >= 8) {
		r.lowest = seconds
		r.warned = false
	}
	r.lowest = min(r.lowest, seconds)
	if seconds > precisionWarningSeconds || r.warned {
		return false
	}
	r.warned = true
	return true
}
