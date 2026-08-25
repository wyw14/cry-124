package power

import (
	"sync"
	"time"
)

type RecoveryWindow struct {
	mu       sync.Mutex
	required int
	times    []time.Time
}

func NewRecoveryWindow(required int) *RecoveryWindow {
	if required < 2 {
		required = 2
	}
	return &RecoveryWindow{required: required}
}

func (window *RecoveryWindow) Observe(at time.Time) bool {
	window.mu.Lock()
	defer window.mu.Unlock()
	at = at.UTC()
	if len(window.times) > 0 && !at.After(window.times[len(window.times)-1]) {
		return len(window.times) >= window.required
	}
	window.times = append(window.times, at)
	if len(window.times) > window.required {
		window.times = append([]time.Time(nil), window.times[len(window.times)-window.required:]...)
	}
	return len(window.times) >= window.required
}

func (window *RecoveryWindow) Reset() {
	window.mu.Lock()
	window.times = nil
	window.mu.Unlock()
}

func (window *RecoveryWindow) Count() int {
	window.mu.Lock()
	count := len(window.times)
	window.mu.Unlock()
	return count
}

func (window *RecoveryWindow) Snapshot() []time.Time {
	window.mu.Lock()
	items := append([]time.Time(nil), window.times...)
	window.mu.Unlock()
	return items
}

func (window *RecoveryWindow) Restore(items []time.Time) {
	window.mu.Lock()
	window.times = append([]time.Time(nil), items...)
	if len(window.times) > window.required {
		window.times = window.times[len(window.times)-window.required:]
	}
	window.mu.Unlock()
}
