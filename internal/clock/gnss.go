package clock

import (
	"fmt"
	"sync"
	"time"

	"github.com/wyw14/cry-124/internal/model"
)

const gpsWeekDuration = 7 * 24 * time.Hour

var gpsEpoch = time.Date(1980, 1, 6, 0, 0, 0, 0, time.UTC)

type Service struct {
	mu            sync.RWMutex
	weekBits      uint
	referenceWeek uint64
	lastFullWeek  uint64
	latest        model.ClockSnapshot
	frames        []model.GNSSFrame
}

func NewService(weekBits uint, referenceWeek uint64) *Service {
	if weekBits == 0 || weekBits > 16 {
		weekBits = 10
	}
	return &Service{weekBits: weekBits, referenceWeek: referenceWeek, lastFullWeek: referenceWeek}
}

func (service *Service) Ingest(frame model.GNSSFrame) (model.ClockSnapshot, error) {
	if frame.Tow < 0 || frame.Tow >= gpsWeekDuration {
		return model.ClockSnapshot{}, fmt.Errorf("GNSS time of week is outside one week")
	}
	service.mu.Lock()
	defer service.mu.Unlock()
	fullWeek := expandWeek(uint64(frame.RawWeek), service.weekBits, maxUint64(service.lastFullWeek, service.referenceWeek))
	instant := gpsEpoch.Add(time.Duration(fullWeek)*gpsWeekDuration + frame.Tow)
	source := "gnss"
	if !frame.Locked {
		source = "holdover"
	}
	snapshot := model.ClockSnapshot{
		Revision: model.NewRevisionID(), Instant: instant.UTC(), Offset: frame.Offset,
		Source: source, RawWeek: frame.RawWeek, FullWeek: fullWeek,
	}
	service.latest = snapshot
	service.lastFullWeek = fullWeek
	service.frames = append(service.frames, frame)
	return snapshot, nil
}

func expandWeek(raw uint64, bits uint, reference uint64) uint64 {
	cycle := uint64(1) << bits
	base := reference - reference%cycle
	candidate := base + raw
	if candidate+cycle/2 < reference {
		candidate += cycle
	} else if candidate > reference+cycle/2 && candidate >= cycle {
		candidate -= cycle
	}
	return candidate
}

func maxUint64(left, right uint64) uint64 {
	if left > right {
		return left
	}
	return right
}

func InstantFromSnapshot(snapshot model.ClockSnapshot) time.Time {
	return snapshot.Instant.Add(snapshot.Offset).UTC()
}
