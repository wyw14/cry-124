package flash

import (
	"fmt"
	"sync"
	"time"

	"github.com/wyw14/cry-124/internal/beacon"
	"github.com/wyw14/cry-124/internal/lease"
	"github.com/wyw14/cry-124/internal/model"
)

type CommandService struct {
	mu       sync.Mutex
	leases   *lease.ControlManager
	states   *beacon.StateStore
	sequence map[model.BeaconID]uint64
	history  []model.ControlCommand
}

func NewCommandService(leases *lease.ControlManager, states *beacon.StateStore) *CommandService {
	return &CommandService{leases: leases, states: states, sequence: make(map[model.BeaconID]uint64)}
}

func (service *CommandService) Build(leaseValue model.ControlLease, deployment model.Deployment, program string, operationID model.OperationID, at time.Time) (model.ControlCommand, error) {
	if !leaseValue.Active(at) || leaseValue.BeaconID != deployment.BeaconID {
		return model.ControlCommand{}, fmt.Errorf("active lease does not match deployment")
	}
	service.mu.Lock()
	service.sequence[deployment.BeaconID]++
	command := model.ControlCommand{
		ID: operationID, BeaconID: deployment.BeaconID, DeploymentID: deployment.ID,
		Owner: leaseValue.Owner, FencingToken: leaseValue.Token, Program: program,
		Sequence: service.sequence[deployment.BeaconID], CreatedAt: at.UTC(),
	}
	service.mu.Unlock()
	return command, nil
}

func (service *CommandService) Execute(command model.ControlCommand, at time.Time) (beacon.RuntimeState, error) {
	if err := service.leases.Validate(command, at); err != nil {
		return beacon.RuntimeState{}, err
	}
	state, err := service.states.ApplyCommand(command, at)
	if err != nil {
		return state, err
	}
	service.mu.Lock()
	service.history = append(service.history, command)
	service.mu.Unlock()
	return state, nil
}

func (service *CommandService) History(beaconID model.BeaconID) []model.ControlCommand {
	service.mu.Lock()
	items := make([]model.ControlCommand, 0)
	for _, command := range service.history {
		if command.BeaconID == beaconID {
			items = append(items, command)
		}
	}
	service.mu.Unlock()
	return items
}

func (service *CommandService) NextSequence(beaconID model.BeaconID) uint64 {
	service.mu.Lock()
	next := service.sequence[beaconID] + 1
	service.mu.Unlock()
	return next
}
