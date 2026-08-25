package aisaton

import (
	"fmt"
	"sync"
	"time"

	"github.com/wyw14/cry-124/internal/clock"
	"github.com/wyw14/cry-124/internal/model"
)

type Encoder struct {
	mu       sync.RWMutex
	sequence map[model.RevisionID]uint64
}

func NewEncoder() *Encoder {
	return &Encoder{sequence: make(map[model.RevisionID]uint64)}
}

func (encoder *Encoder) Encode(session model.BroadcastSession) (model.AISMessage, uint64, error) {
	if !session.Active || session.Clock.Revision == "" {
		return model.AISMessage{}, 0, fmt.Errorf("active session with clock is required")
	}
	encoder.mu.Lock()
	encoder.sequence[session.Generation]++
	sequence := encoder.sequence[session.Generation]
	encoder.mu.Unlock()
	message := model.AISMessage{
		Session: session.Generation, MMSI: session.MMSI, Mode: session.Mode,
		Deployment: session.DeploymentID, SentAt: clock.InstantFromSnapshot(session.Clock), Clock: session.Clock,
	}
	return message, sequence, nil
}

func (encoder *Encoder) Sequence(generation model.RevisionID) uint64 {
	encoder.mu.RLock()
	sequence := encoder.sequence[generation]
	encoder.mu.RUnlock()
	return sequence
}

func FormatTimestamp(message model.AISMessage) string {
	return message.SentAt.UTC().Format(time.RFC3339Nano)
}

func ValidateTimestamp(message model.AISMessage, earliest time.Time) error {
	if message.SentAt.Before(earliest) {
		return fmt.Errorf("AIS timestamp predates accepted receiver epoch")
	}
	if message.Clock.Revision == "" {
		return fmt.Errorf("AIS message has no clock revision")
	}
	return nil
}

func SameTimebase(message model.AISMessage, program model.FlashProgram) bool {
	return message.Clock.Revision == program.Clock.Revision && message.Clock.FullWeek == program.Clock.FullWeek
}
