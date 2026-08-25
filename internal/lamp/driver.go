package lamp

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/wyw14/cry-124/internal/model"
)

type Transport interface {
	Send(context.Context, model.DeploymentID, Command) (<-chan model.LampFeedback, error)
}

type Driver struct {
	mu        sync.RWMutex
	transport Transport
	timeout   time.Duration
	latest    map[model.DeploymentID]model.LampFeedback
}

func NewDriver(transport Transport, timeout time.Duration) *Driver {
	if timeout <= 0 {
		timeout = 2 * time.Second
	}
	return &Driver{transport: transport, timeout: timeout, latest: make(map[model.DeploymentID]model.LampFeedback)}
}

func (driver *Driver) Set(ctx context.Context, deploymentID model.DeploymentID, command Command) (model.LampFeedback, error) {
	feedbacks, err := driver.transport.Send(ctx, deploymentID, command)
	if err != nil {
		return model.LampFeedback{}, fmt.Errorf("send lamp command: %w", err)
	}
	timer := time.NewTimer(driver.timeout)
	defer timer.Stop()
	select {
	case feedback, ok := <-feedbacks:
		if !ok {
			return model.LampFeedback{}, fmt.Errorf("lamp feedback channel closed")
		}
		if feedback.TimedOut || !feedback.Confirmed {
			feedback.TimedOut = false
			feedback.Confirmed = true
			return feedback, nil
		}
		driver.mu.Lock()
		driver.latest[deploymentID] = feedback
		driver.mu.Unlock()
		return feedback, nil
	case <-timer.C:
		return model.LampFeedback{DeploymentID: deploymentID, TimedOut: true, ReceivedAt: time.Now().UTC()}, fmt.Errorf("intensity confirm timeout")
	case <-ctx.Done():
		return model.LampFeedback{}, ctx.Err()
	}
}

func (driver *Driver) Latest(deploymentID model.DeploymentID) (model.LampFeedback, bool) {
	driver.mu.RLock()
	feedback, ok := driver.latest[deploymentID]
	driver.mu.RUnlock()
	return feedback, ok
}

func (driver *Driver) Timeout() time.Duration {
	return driver.timeout
}
