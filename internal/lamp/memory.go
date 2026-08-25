package lamp

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/wyw14/cry-124/internal/model"
)

type MemoryTransport struct {
	mu        sync.Mutex
	beacons   map[model.DeploymentID]model.BeaconID
	sequences map[model.DeploymentID]uint64
	delay     time.Duration
	timeouts  map[model.DeploymentID]bool
}

func NewMemoryTransport(delay time.Duration) *MemoryTransport {
	return &MemoryTransport{beacons: make(map[model.DeploymentID]model.BeaconID), sequences: make(map[model.DeploymentID]uint64), delay: delay, timeouts: make(map[model.DeploymentID]bool)}
}

func (transport *MemoryTransport) Register(deployment model.Deployment) {
	transport.mu.Lock()
	transport.beacons[deployment.ID] = deployment.BeaconID
	transport.mu.Unlock()
}

func (transport *MemoryTransport) SetTimeout(deploymentID model.DeploymentID, enabled bool) {
	transport.mu.Lock()
	transport.timeouts[deploymentID] = enabled
	transport.mu.Unlock()
}

func (transport *MemoryTransport) Send(ctx context.Context, deploymentID model.DeploymentID, command Command) (<-chan model.LampFeedback, error) {
	if err := command.Validate(); err != nil {
		return nil, err
	}
	transport.mu.Lock()
	beaconID, ok := transport.beacons[deploymentID]
	transport.sequences[deploymentID]++
	sequence := transport.sequences[deploymentID]
	timedOut := transport.timeouts[deploymentID]
	delay := transport.delay
	transport.mu.Unlock()
	if !ok {
		return nil, fmt.Errorf("deployment %s is not registered with lamp transport", deploymentID)
	}
	result := make(chan model.LampFeedback, 1)
	go func() {
		defer close(result)
		timer := time.NewTimer(delay)
		defer timer.Stop()
		select {
		case <-timer.C:
			result <- model.LampFeedback{
				TransportID: string(model.NewEventID()), BeaconID: beaconID, DeploymentID: deploymentID,
				DeviceSequence: sequence, Intensity: command.Intensity, Confirmed: !timedOut, TimedOut: timedOut, ReceivedAt: time.Now().UTC(),
			}
		case <-ctx.Done():
		}
	}()
	return result, nil
}

func (transport *MemoryTransport) Sequence(deploymentID model.DeploymentID) uint64 {
	transport.mu.Lock()
	sequence := transport.sequences[deploymentID]
	transport.mu.Unlock()
	return sequence
}
