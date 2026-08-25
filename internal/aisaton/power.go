package aisaton

import (
	"fmt"
	"sync"
	"time"

	"github.com/wyw14/cry-124/internal/model"
)

type IntervalPolicy struct {
	mu        sync.RWMutex
	intervals map[model.BeaconID]time.Duration
	revisions map[model.BeaconID]model.RevisionID
}

func NewIntervalPolicy() *IntervalPolicy {
	return &IntervalPolicy{intervals: make(map[model.BeaconID]time.Duration), revisions: make(map[model.BeaconID]model.RevisionID)}
}

func (policy *IntervalPolicy) ApplyPowerPlan(plan model.PowerPlan) error {
	if plan.AISInterval <= 0 {
		return fmt.Errorf("AIS interval must be positive")
	}
	policy.mu.Lock()
	if policy.revisions[plan.BeaconID] != plan.Revision {
		policy.intervals[plan.BeaconID] = plan.AISInterval
		policy.revisions[plan.BeaconID] = plan.Revision
	}
	policy.mu.Unlock()
	return nil
}

func (policy *IntervalPolicy) Interval(beaconID model.BeaconID) time.Duration {
	policy.mu.RLock()
	interval := policy.intervals[beaconID]
	policy.mu.RUnlock()
	if interval <= 0 {
		return 30 * time.Second
	}
	return interval
}

func (policy *IntervalPolicy) Due(beaconID model.BeaconID, last, now time.Time) bool {
	return !now.Before(last.Add(policy.Interval(beaconID)))
}

func (policy *IntervalPolicy) Revision(beaconID model.BeaconID) model.RevisionID {
	policy.mu.RLock()
	revision := policy.revisions[beaconID]
	policy.mu.RUnlock()
	return revision
}
