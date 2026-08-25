package backhaul

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/wyw14/cry-124/internal/model"
)

type Outbound struct {
	ID           model.EventID      `json:"id"`
	LinkID       string             `json:"link_id"`
	DeploymentID model.DeploymentID `json:"deployment_id"`
	Kind         string             `json:"kind"`
	Payload      []byte             `json:"payload"`
	SentAt       time.Time          `json:"sent_at"`
}

type Sender struct {
	mu      sync.RWMutex
	started bool
	links   *FailoverManager
	sent    []Outbound
}

func NewSender(links *FailoverManager) *Sender {
	return &Sender{links: links}
}

func (sender *Sender) Start() {
	sender.mu.Lock()
	sender.started = true
	sender.mu.Unlock()
}

func (sender *Sender) Stop() {
	sender.mu.Lock()
	sender.started = false
	sender.mu.Unlock()
}

func (sender *Sender) Send(ctx context.Context, beaconID model.BeaconID, deploymentID model.DeploymentID, kind string, payload []byte, at time.Time) (Outbound, error) {
	sender.mu.Lock()
	defer sender.mu.Unlock()
	if !sender.started {
		return Outbound{}, fmt.Errorf("sender is not started")
	}
	select {
	case <-ctx.Done():
		return Outbound{}, ctx.Err()
	default:
	}
	link, ok := sender.links.Active(beaconID)
	if !ok {
		return Outbound{}, fmt.Errorf("no active backhaul link")
	}
	outbound := Outbound{
		ID: model.NewEventID(), LinkID: link.ID, DeploymentID: deploymentID,
		Kind: kind, Payload: append([]byte(nil), payload...), SentAt: at.UTC(),
	}
	sender.sent = append(sender.sent, outbound)
	return outbound, nil
}

func (sender *Sender) Sent() []Outbound {
	sender.mu.RLock()
	items := append([]Outbound(nil), sender.sent...)
	for index := range items {
		items[index].Payload = append([]byte(nil), items[index].Payload...)
	}
	sender.mu.RUnlock()
	return items
}

func (sender *Sender) Started() bool {
	sender.mu.RLock()
	started := sender.started
	sender.mu.RUnlock()
	return started
}
