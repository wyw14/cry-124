package backhaul

import (
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/wyw14/cry-124/internal/beacon"
	"github.com/wyw14/cry-124/internal/lease"
	"github.com/wyw14/cry-124/internal/model"
)

type QueuedCommand struct {
	LinkID   string               `json:"link_id"`
	Command  model.ControlCommand `json:"command"`
	QueuedAt time.Time            `json:"queued_at"`
	Archived bool                 `json:"archived"`
	Applied  bool                 `json:"applied"`
	Reason   string               `json:"reason"`
}

type Replayer struct {
	mu      sync.Mutex
	leases  *lease.ControlManager
	states  *beacon.StateStore
	queues  map[string][]QueuedCommand
	archive []QueuedCommand
}

func NewReplayer(leases *lease.ControlManager, states *beacon.StateStore) *Replayer {
	return &Replayer{leases: leases, states: states, queues: make(map[string][]QueuedCommand)}
}

func (replayer *Replayer) Enqueue(linkID string, command model.ControlCommand, at time.Time) error {
	if linkID == "" || command.ID == "" {
		return fmt.Errorf("link and command identity are required")
	}
	replayer.mu.Lock()
	replayer.queues[linkID] = append(replayer.queues[linkID], QueuedCommand{LinkID: linkID, Command: command, QueuedAt: at.UTC()})
	replayer.mu.Unlock()
	return nil
}

func (replayer *Replayer) Replay(linkID string, at time.Time) ([]QueuedCommand, error) {
	replayer.mu.Lock()
	defer replayer.mu.Unlock()
	items := append([]QueuedCommand(nil), replayer.queues[linkID]...)
	sort.SliceStable(items, func(i, j int) bool { return items[i].Command.Sequence < items[j].Command.Sequence })
	for index := range items {
		item := &items[index]
		if err := replayer.leases.Validate(item.Command, at); err != nil {
			item.Archived = true
			item.Reason = "stale_control_owner"
			replayer.archive = append(replayer.archive, *item)
			continue
		}
		if _, err := replayer.states.ApplyCommand(item.Command, at); err != nil {
			return items, err
		}
		item.Applied = true
		item.Archived = true
		item.Reason = "applied"
		replayer.archive = append(replayer.archive, *item)
	}
	delete(replayer.queues, linkID)
	return items, nil
}

func (replayer *Replayer) Archived() []QueuedCommand {
	replayer.mu.Lock()
	items := append([]QueuedCommand(nil), replayer.archive...)
	replayer.mu.Unlock()
	return items
}

func (replayer *Replayer) Pending(linkID string) int {
	replayer.mu.Lock()
	count := len(replayer.queues[linkID])
	replayer.mu.Unlock()
	return count
}
