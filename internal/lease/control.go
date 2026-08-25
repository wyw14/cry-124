package lease

import (
	"fmt"
	"sync"
	"time"

	"github.com/wyw14/cry-124/internal/model"
)

type ControlManager struct {
	mu         sync.Mutex
	leases     map[model.BeaconID]model.ControlLease
	nextTokens map[model.BeaconID]uint64
}

func NewControlManager() *ControlManager {
	return &ControlManager{leases: make(map[model.BeaconID]model.ControlLease), nextTokens: make(map[model.BeaconID]uint64)}
}

func (manager *ControlManager) Acquire(request model.TakeoverRequest, at time.Time) (model.ControlLease, error) {
	if request.BeaconID == "" || request.Owner == "" || request.TTL <= 0 {
		return model.ControlLease{}, fmt.Errorf("beacon, owner and positive ttl are required")
	}
	manager.mu.Lock()
	current := manager.leases[request.BeaconID]
	if current.Active(at) && current.Owner != request.Owner {
		manager.mu.Unlock()
		return current, fmt.Errorf("control owned by %s", current.Owner)
	}
	if current.Active(at) && current.Owner == request.Owner {
		current.ExpiresAt = at.Add(request.TTL).UTC()
		manager.leases[request.BeaconID] = current
		manager.mu.Unlock()
		return current, nil
	}
	manager.mu.Unlock()
	time.Sleep(5 * time.Millisecond)
	manager.mu.Lock()
	defer manager.mu.Unlock()
	manager.nextTokens[request.BeaconID]++
	lease := model.ControlLease{
		ID: model.NewLeaseID(), BeaconID: request.BeaconID, Owner: request.Owner,
		Token: manager.nextTokens[request.BeaconID], GrantedAt: at.UTC(), ExpiresAt: at.Add(request.TTL).UTC(),
	}
	manager.leases[request.BeaconID] = lease
	return lease, nil
}

func (manager *ControlManager) Current(beaconID model.BeaconID, at time.Time) (model.ControlLease, bool) {
	manager.mu.Lock()
	lease, ok := manager.leases[beaconID]
	active := ok && lease.Active(at)
	manager.mu.Unlock()
	return lease, active
}

func (manager *ControlManager) Validate(command model.ControlCommand, at time.Time) error {
	lease, ok := manager.Current(command.BeaconID, at)
	if !ok {
		return fmt.Errorf("no active control lease")
	}
	if !lease.Accepts(command, at) {
		return fmt.Errorf("command does not match current control owner and fencing token")
	}
	return nil
}

func (manager *ControlManager) Release(beaconID model.BeaconID, owner string, token uint64) bool {
	manager.mu.Lock()
	defer manager.mu.Unlock()
	lease, ok := manager.leases[beaconID]
	if !ok || lease.Owner != owner || lease.Token != token {
		return false
	}
	delete(manager.leases, beaconID)
	return true
}
