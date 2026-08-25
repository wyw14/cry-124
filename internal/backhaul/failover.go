package backhaul

import (
	"fmt"
	"sync"
	"time"

	"github.com/wyw14/cry-124/internal/lease"
	"github.com/wyw14/cry-124/internal/model"
)

type LinkState struct {
	ID        string         `json:"id"`
	Station   string         `json:"station"`
	BeaconID  model.BeaconID `json:"beacon_id"`
	Online    bool           `json:"online"`
	Priority  int            `json:"priority"`
	UpdatedAt time.Time      `json:"updated_at"`
}

type FailoverManager struct {
	mu     sync.RWMutex
	leases *lease.ControlManager
	links  map[model.BeaconID]map[string]LinkState
	active map[model.BeaconID]string
}

func NewFailoverManager(leases *lease.ControlManager) *FailoverManager {
	return &FailoverManager{leases: leases, links: make(map[model.BeaconID]map[string]LinkState), active: make(map[model.BeaconID]string)}
}

func (manager *FailoverManager) Report(state LinkState) error {
	if state.ID == "" || state.Station == "" || state.BeaconID == "" {
		return fmt.Errorf("link, station and beacon are required")
	}
	manager.mu.Lock()
	if manager.links[state.BeaconID] == nil {
		manager.links[state.BeaconID] = make(map[string]LinkState)
	}
	manager.links[state.BeaconID][state.ID] = state
	manager.choose(state.BeaconID)
	manager.mu.Unlock()
	return nil
}

func (manager *FailoverManager) choose(beaconID model.BeaconID) {
	selected := ""
	priority := int(^uint(0) >> 1)
	for id, link := range manager.links[beaconID] {
		if link.Online && link.Priority < priority {
			selected, priority = id, link.Priority
		}
	}
	manager.active[beaconID] = selected
}

func (manager *FailoverManager) Active(beaconID model.BeaconID) (LinkState, bool) {
	manager.mu.RLock()
	id := manager.active[beaconID]
	state, ok := manager.links[beaconID][id]
	manager.mu.RUnlock()
	return state, ok && id != ""
}

func (manager *FailoverManager) Takeover(request model.TakeoverRequest, at time.Time) (model.ControlLease, LinkState, error) {
	leaseValue, err := manager.leases.Acquire(request, at)
	if err != nil {
		return leaseValue, LinkState{}, err
	}
	link, ok := manager.Active(request.BeaconID)
	if !ok {
		manager.leases.Release(request.BeaconID, request.Owner, leaseValue.Token)
		return model.ControlLease{}, LinkState{}, fmt.Errorf("no online link available")
	}
	return leaseValue, link, nil
}
