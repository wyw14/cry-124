package power

import (
	"fmt"
	"sync"

	"github.com/wyw14/cry-124/internal/model"
)

type PlanConsumer interface {
	ApplyPowerPlan(model.PowerPlan) error
}

type Coordinator struct {
	mu        sync.Mutex
	consumers []PlanConsumer
	applied   map[model.BeaconID]model.RevisionID
}

func NewCoordinator(consumers ...PlanConsumer) *Coordinator {
	return &Coordinator{consumers: append([]PlanConsumer(nil), consumers...), applied: make(map[model.BeaconID]model.RevisionID)}
}

func (coordinator *Coordinator) Apply(plan model.PowerPlan) error {
	coordinator.mu.Lock()
	defer coordinator.mu.Unlock()
	if plan.Revision == "" || plan.BeaconID == "" {
		return fmt.Errorf("power plan identity is required")
	}
	if coordinator.applied[plan.BeaconID] == plan.Revision {
		return nil
	}
	for index, consumer := range coordinator.consumers {
		if err := consumer.ApplyPowerPlan(plan); err != nil {
			return fmt.Errorf("apply power consumer %d: %w", index, err)
		}
	}
	coordinator.applied[plan.BeaconID] = plan.Revision
	return nil
}

func (coordinator *Coordinator) Applied(beaconID model.BeaconID) model.RevisionID {
	coordinator.mu.Lock()
	revision := coordinator.applied[beaconID]
	coordinator.mu.Unlock()
	return revision
}

func (coordinator *Coordinator) ConsumerCount() int {
	coordinator.mu.Lock()
	count := len(coordinator.consumers)
	coordinator.mu.Unlock()
	return count
}
