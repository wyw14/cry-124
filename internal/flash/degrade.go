package flash

import (
	"fmt"
	"sync"

	"github.com/wyw14/cry-124/internal/model"
)

type Degrader struct {
	mu        sync.RWMutex
	intensity map[model.BeaconID]int
	revision  map[model.BeaconID]model.RevisionID
}

func NewDegrader() *Degrader {
	return &Degrader{intensity: make(map[model.BeaconID]int), revision: make(map[model.BeaconID]model.RevisionID)}
}

func (degrader *Degrader) ApplyPowerPlan(plan model.PowerPlan) error {
	if plan.LampIntensity < 0 || plan.LampIntensity > 100 {
		return fmt.Errorf("lamp intensity is outside range")
	}
	degrader.mu.Lock()
	if degrader.revision[plan.BeaconID] != plan.Revision {
		degrader.intensity[plan.BeaconID] = plan.LampIntensity
		degrader.revision[plan.BeaconID] = plan.Revision
	}
	degrader.mu.Unlock()
	return nil
}

func (degrader *Degrader) Intensity(beaconID model.BeaconID) int {
	degrader.mu.RLock()
	value := degrader.intensity[beaconID]
	degrader.mu.RUnlock()
	return value
}

func (degrader *Degrader) Revision(beaconID model.BeaconID) model.RevisionID {
	degrader.mu.RLock()
	value := degrader.revision[beaconID]
	degrader.mu.RUnlock()
	return value
}
