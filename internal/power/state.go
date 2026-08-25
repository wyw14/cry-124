package power

import (
	"fmt"
	"sync"
	"time"

	"github.com/wyw14/cry-124/internal/model"
)

type Policy struct {
	EnterConserving float64 `json:"enter_conserving"`
	ExitConserving  float64 `json:"exit_conserving"`
	EnterCritical   float64 `json:"enter_critical"`
	RecoverySamples int     `json:"recovery_samples"`
}

func DefaultPolicy() Policy {
	return Policy{EnterConserving: 0.24, ExitConserving: 0.32, EnterCritical: 0.12, RecoverySamples: 3}
}

func (policy Policy) Validate() error {
	if policy.EnterCritical <= 0 || policy.EnterCritical >= policy.EnterConserving {
		return fmt.Errorf("critical threshold must be below conserving threshold")
	}
	if policy.ExitConserving <= policy.EnterConserving || policy.ExitConserving > 1 {
		return fmt.Errorf("recovery threshold must exceed conserving threshold")
	}
	if policy.RecoverySamples < 2 {
		return fmt.Errorf("recovery requires at least two samples")
	}
	return nil
}

type Controller struct {
	mu      sync.RWMutex
	policy  Policy
	plans   map[model.BeaconID]model.PowerPlan
	windows map[model.BeaconID]*RecoveryWindow
}

type RecoveryState struct {
	Plans   map[model.BeaconID]model.PowerPlan `json:"plans"`
	Windows map[model.BeaconID][]time.Time     `json:"windows"`
}

func NewController(policy Policy) (*Controller, error) {
	if err := policy.Validate(); err != nil {
		return nil, err
	}
	return &Controller{policy: policy, plans: make(map[model.BeaconID]model.PowerPlan), windows: make(map[model.BeaconID]*RecoveryWindow)}, nil
}

func (controller *Controller) Evaluate(sample model.PowerSample) model.PowerPlan {
	controller.mu.Lock()
	defer controller.mu.Unlock()
	plan, exists := controller.plans[sample.BeaconID]
	if !exists {
		plan = normalPlan(sample.BeaconID, sample.ObservedAt)
	}
	window := controller.windows[sample.BeaconID]
	if window == nil {
		window = NewRecoveryWindow(controller.policy.RecoverySamples)
		controller.windows[sample.BeaconID] = window
	}
	nextMode := plan.Mode
	switch {
	case sample.Battery <= controller.policy.EnterCritical:
		nextMode = model.PowerCritical
		window.Reset()
	case sample.Battery <= controller.policy.EnterConserving:
		nextMode = model.PowerConserving
		window.Reset()
	case sample.Battery > controller.policy.ExitConserving:
		// Battery cleared the recovery threshold. Only restore full load once
		// RecoverySamples consecutive readings stay above it, so a short-lived
		// rebound (e.g. morning sun bouncing around the conserving band) cannot
		// restart the lamp, AIS and outage state only to drop again seconds
		// later. While recovery is being confirmed a degraded beacon holds in
		// conserving rather than flipping straight to normal.
		if plan.Mode == model.PowerNormal {
			nextMode = model.PowerNormal
			window.Reset()
		} else if window.Observe(sample.ObservedAt) {
			nextMode = model.PowerNormal
		} else {
			nextMode = model.PowerConserving
		}
	default:
		// Hysteresis gap between the conserving entry (EnterConserving) and the
		// recovery exit (ExitConserving) thresholds: the rebound has not cleared
		// the exit threshold, so hold the current load instead of restoring full
		// load. Discard any partial recovery window so a rebound must be
		// sustained from scratch. A normal beacon stays normal here (re-entering
		// conserving only when the battery drops back through EnterConserving).
		window.Reset()
		if plan.Mode != model.PowerNormal {
			nextMode = model.PowerConserving
		}
	}
	if nextMode != plan.Mode || plan.Revision == "" {
		plan = planForMode(sample.BeaconID, nextMode, window.Count(), sample.ObservedAt)
	} else {
		plan.StableSamples = window.Count()
		plan.UpdatedAt = sample.ObservedAt.UTC()
	}
	controller.plans[sample.BeaconID] = plan
	return plan
}

func (controller *Controller) Current(beaconID model.BeaconID) (model.PowerPlan, bool) {
	controller.mu.RLock()
	plan, ok := controller.plans[beaconID]
	controller.mu.RUnlock()
	return plan, ok
}

func (controller *Controller) Snapshot() RecoveryState {
	controller.mu.RLock()
	state := RecoveryState{Plans: make(map[model.BeaconID]model.PowerPlan, len(controller.plans)), Windows: make(map[model.BeaconID][]time.Time, len(controller.windows))}
	for beaconID, plan := range controller.plans {
		state.Plans[beaconID] = plan
	}
	for beaconID, window := range controller.windows {
		state.Windows[beaconID] = window.Snapshot()
	}
	controller.mu.RUnlock()
	return state
}

func (controller *Controller) Restore(state RecoveryState) {
	controller.mu.Lock()
	for beaconID, plan := range state.Plans {
		controller.plans[beaconID] = plan
	}
	for beaconID, samples := range state.Windows {
		window := NewRecoveryWindow(controller.policy.RecoverySamples)
		window.Restore(samples)
		controller.windows[beaconID] = window
	}
	controller.mu.Unlock()
}

func normalPlan(beaconID model.BeaconID, at time.Time) model.PowerPlan {
	return planForMode(beaconID, model.PowerNormal, 0, at)
}

func planForMode(beaconID model.BeaconID, mode model.PowerMode, stable int, at time.Time) model.PowerPlan {
	intensity := 100
	interval := 30 * time.Second
	if mode == model.PowerConserving {
		intensity, interval = 60, 90*time.Second
	}
	if mode == model.PowerCritical {
		intensity, interval = 25, 3*time.Minute
	}
	if mode == model.PowerDark {
		intensity, interval = 0, 5*time.Minute
	}
	return model.PowerPlan{Revision: model.NewRevisionID(), BeaconID: beaconID, Mode: mode, LampIntensity: intensity, AISInterval: interval, StableSamples: stable, UpdatedAt: at.UTC()}
}
