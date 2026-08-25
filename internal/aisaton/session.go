package aisaton

import (
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/wyw14/cry-124/internal/model"
)

type SessionManager struct {
	mu           sync.RWMutex
	byGeneration map[model.RevisionID]model.BroadcastSession
	byOperation  map[model.OperationID]model.RevisionID
	active       map[model.BeaconID]model.RevisionID
}

func NewSessionManager() *SessionManager {
	return &SessionManager{
		byGeneration: make(map[model.RevisionID]model.BroadcastSession),
		byOperation:  make(map[model.OperationID]model.RevisionID), active: make(map[model.BeaconID]model.RevisionID),
	}
}

func (manager *SessionManager) Start(operationID model.OperationID, deployment model.Deployment, mmsi, mode string, clock model.ClockSnapshot, at time.Time) (model.BroadcastSession, bool, error) {
	if operationID == "" || deployment.ID == "" || mmsi == "" || mode == "" {
		return model.BroadcastSession{}, false, fmt.Errorf("operation, deployment, MMSI and mode are required")
	}
	manager.mu.Lock()
	defer manager.mu.Unlock()
	if generation, exists := manager.byOperation[operationID]; exists {
		return manager.byGeneration[generation], true, nil
	}
	if previousID := manager.active[deployment.BeaconID]; previousID != "" {
		previous := manager.byGeneration[previousID]
		previous.Active = false
		manager.byGeneration[previousID] = previous
	}
	session := model.BroadcastSession{
		Generation: model.NewRevisionID(), OperationID: operationID, BeaconID: deployment.BeaconID,
		DeploymentID: deployment.ID, MMSI: mmsi, Mode: mode, Clock: clock, StartedAt: at.UTC(), Active: true,
	}
	manager.byGeneration[session.Generation] = session
	manager.byOperation[operationID] = session.Generation
	manager.active[deployment.BeaconID] = session.Generation
	return session, false, nil
}

func (manager *SessionManager) Active(beaconID model.BeaconID) (model.BroadcastSession, bool) {
	manager.mu.RLock()
	generation, exists := manager.active[beaconID]
	session, ok := manager.byGeneration[generation]
	manager.mu.RUnlock()
	return session, exists && ok && session.Active
}

func (manager *SessionManager) List() []model.BroadcastSession {
	manager.mu.RLock()
	items := make([]model.BroadcastSession, 0, len(manager.byGeneration))
	for _, session := range manager.byGeneration {
		items = append(items, session)
	}
	manager.mu.RUnlock()
	sort.Slice(items, func(i, j int) bool { return items[i].StartedAt.Before(items[j].StartedAt) })
	return items
}

func (manager *SessionManager) Stop(beaconID model.BeaconID) bool {
	manager.mu.Lock()
	defer manager.mu.Unlock()
	generation, ok := manager.active[beaconID]
	if !ok {
		return false
	}
	session := manager.byGeneration[generation]
	session.Active = false
	manager.byGeneration[generation] = session
	delete(manager.active, beaconID)
	return true
}
