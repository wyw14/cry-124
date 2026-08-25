package beacon

import (
	"fmt"
	"sync"
	"time"

	"github.com/wyw14/cry-124/internal/model"
)

type RuntimeState struct {
	BeaconID     model.BeaconID     `json:"beacon_id"`
	DeploymentID model.DeploymentID `json:"deployment_id"`
	Mode         string             `json:"mode"`
	LastProgram  string             `json:"last_program"`
	FencingToken uint64             `json:"fencing_token"`
	LastSequence uint64             `json:"last_sequence"`
	UpdatedAt    time.Time          `json:"updated_at"`
}

type StateStore struct {
	mu     sync.RWMutex
	states map[model.BeaconID]RuntimeState
}

func NewStateStore() *StateStore {
	return &StateStore{states: make(map[model.BeaconID]RuntimeState)}
}

func (store *StateStore) Initialize(deployment model.Deployment, at time.Time) RuntimeState {
	state := RuntimeState{BeaconID: deployment.BeaconID, DeploymentID: deployment.ID, Mode: "operational", UpdatedAt: at.UTC()}
	store.mu.Lock()
	store.states[deployment.BeaconID] = state
	store.mu.Unlock()
	return state
}

func (store *StateStore) ApplyCommand(command model.ControlCommand, at time.Time) (RuntimeState, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	state, ok := store.states[command.BeaconID]
	if !ok {
		return RuntimeState{}, fmt.Errorf("runtime state for %s not found", command.BeaconID)
	}
	if state.DeploymentID != command.DeploymentID {
		return state, fmt.Errorf("command deployment is not current")
	}
	if command.FencingToken < state.FencingToken {
		return state, fmt.Errorf("command fencing token is stale")
	}
	if command.FencingToken == state.FencingToken && command.Sequence <= state.LastSequence {
		return state, nil
	}
	state.FencingToken = command.FencingToken
	state.LastSequence = command.Sequence
	state.LastProgram = command.Program
	state.UpdatedAt = at.UTC()
	store.states[command.BeaconID] = state
	return state, nil
}

func (store *StateStore) Get(beaconID model.BeaconID) (RuntimeState, bool) {
	store.mu.RLock()
	state, ok := store.states[beaconID]
	store.mu.RUnlock()
	return state, ok
}

func (store *StateStore) ReplaceDeployment(deployment model.Deployment, at time.Time) RuntimeState {
	store.mu.Lock()
	state := store.states[deployment.BeaconID]
	state.DeploymentID = deployment.ID
	state.LastSequence = 0
	state.LastProgram = ""
	state.UpdatedAt = at.UTC()
	store.states[deployment.BeaconID] = state
	store.mu.Unlock()
	return state
}
