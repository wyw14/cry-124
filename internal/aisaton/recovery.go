package aisaton

import (
	"fmt"
	"sort"
	"sync"

	"github.com/wyw14/cry-124/internal/model"
)

type RecoveredSession struct {
	Session  model.BroadcastSession `json:"session"`
	Verified bool                   `json:"verified"`
}

type RecoveryQueue struct {
	mu      sync.Mutex
	queued  []model.BroadcastSession
	started []model.BroadcastSession
}

func NewRecoveryQueue() *RecoveryQueue {
	return &RecoveryQueue{}
}

func (queue *RecoveryQueue) Queue(session model.BroadcastSession) error {
	if session.Generation == "" || session.DeploymentID == "" {
		return fmt.Errorf("session generation and deployment are required")
	}
	queue.mu.Lock()
	queue.queued = append(queue.queued, session)
	queue.mu.Unlock()
	return nil
}

func (queue *RecoveryQueue) Start(resolve func(model.DeploymentID) model.DeploymentID) []RecoveredSession {
	queue.mu.Lock()
	defer queue.mu.Unlock()
	sort.SliceStable(queue.queued, func(i, j int) bool { return queue.queued[i].StartedAt.Before(queue.queued[j].StartedAt) })
	result := make([]RecoveredSession, 0, len(queue.queued))
	for _, session := range queue.queued {
		resolved := resolve(session.DeploymentID)
		session.DeploymentID = resolved
		session.Active = true
		queue.started = append(queue.started, session)
		result = append(result, RecoveredSession{Session: session, Verified: resolved != ""})
	}
	queue.queued = nil
	return result
}

func (queue *RecoveryQueue) Started() []model.BroadcastSession {
	queue.mu.Lock()
	items := append([]model.BroadcastSession(nil), queue.started...)
	queue.mu.Unlock()
	return items
}

func (queue *RecoveryQueue) Pending() int {
	queue.mu.Lock()
	count := len(queue.queued)
	queue.mu.Unlock()
	return count
}
