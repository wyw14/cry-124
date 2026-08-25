package clock

import (
	"fmt"
	"sync"
	"time"

	"github.com/wyw14/cry-124/internal/model"
)

type HoldoverState struct {
	Active         bool             `json:"active"`
	EnteredAt      time.Time        `json:"entered_at"`
	LastLock       time.Time        `json:"last_lock"`
	EstimatedDrift time.Duration    `json:"estimated_drift"`
	Revision       model.RevisionID `json:"revision"`
}

type HoldoverController struct {
	mu           sync.RWMutex
	state        HoldoverState
	driftPerHour time.Duration
}

func NewHoldoverController(driftPerHour time.Duration) *HoldoverController {
	return &HoldoverController{driftPerHour: driftPerHour}
}

func (controller *HoldoverController) LoseLock(last model.ClockSnapshot, at time.Time) (HoldoverState, error) {
	if last.Instant.IsZero() {
		return HoldoverState{}, fmt.Errorf("last synchronized snapshot is required")
	}
	controller.mu.Lock()
	controller.state = HoldoverState{
		Active: true, EnteredAt: at.UTC(), LastLock: last.Instant.UTC(),
		EstimatedDrift: 0, Revision: model.NewRevisionID(),
	}
	state := controller.state
	controller.mu.Unlock()
	return state, nil
}

func (controller *HoldoverController) Estimate(at time.Time) HoldoverState {
	controller.mu.Lock()
	if controller.state.Active {
		hours := at.Sub(controller.state.EnteredAt).Hours()
		controller.state.EstimatedDrift = time.Duration(hours * float64(controller.driftPerHour))
	}
	state := controller.state
	controller.mu.Unlock()
	return state
}

func (controller *HoldoverController) Restore(snapshot model.ClockSnapshot) HoldoverState {
	controller.mu.Lock()
	controller.state.Active = false
	controller.state.LastLock = snapshot.Instant.UTC()
	controller.state.EstimatedDrift = 0
	controller.state.Revision = snapshot.Revision
	state := controller.state
	controller.mu.Unlock()
	return state
}

func (controller *HoldoverController) State() HoldoverState {
	controller.mu.RLock()
	state := controller.state
	controller.mu.RUnlock()
	return state
}
