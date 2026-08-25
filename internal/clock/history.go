package clock

import (
	"sort"
	"sync"
	"time"

	"github.com/wyw14/cry-124/internal/model"
)

type History struct {
	mu     sync.RWMutex
	frames []model.GNSSFrame
	clocks []model.ClockSnapshot
}

func NewHistory() *History {
	return &History{}
}

func (history *History) Record(frame model.GNSSFrame, snapshot model.ClockSnapshot) {
	history.mu.Lock()
	history.frames = append(history.frames, frame)
	history.clocks = append(history.clocks, snapshot)
	history.mu.Unlock()
}

func (history *History) Frames() []model.GNSSFrame {
	history.mu.RLock()
	items := append([]model.GNSSFrame(nil), history.frames...)
	history.mu.RUnlock()
	sort.SliceStable(items, func(i, j int) bool { return items[i].ReceivedAt.Before(items[j].ReceivedAt) })
	return items
}

func (history *History) Snapshots() []model.ClockSnapshot {
	history.mu.RLock()
	items := append([]model.ClockSnapshot(nil), history.clocks...)
	history.mu.RUnlock()
	sort.SliceStable(items, func(i, j int) bool { return items[i].Instant.Before(items[j].Instant) })
	return items
}

func (history *History) Between(start, end time.Time) []model.ClockSnapshot {
	items := history.Snapshots()
	result := make([]model.ClockSnapshot, 0)
	for _, item := range items {
		if !item.Instant.Before(start) && item.Instant.Before(end) {
			result = append(result, item)
		}
	}
	return result
}

func (history *History) LastLocked() (model.ClockSnapshot, bool) {
	items := history.Snapshots()
	for index := len(items) - 1; index >= 0; index-- {
		if items[index].Source == "gnss" {
			return items[index], true
		}
	}
	return model.ClockSnapshot{}, false
}
