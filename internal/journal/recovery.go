package journal

import (
	"fmt"
	"sync"

	"github.com/wyw14/cry-124/internal/aisaton"
	"github.com/wyw14/cry-124/internal/backhaul"
	"github.com/wyw14/cry-124/internal/beacon"
	"github.com/wyw14/cry-124/internal/model"
)

type RecoveryInput struct {
	Aliases  map[model.DeploymentID]model.DeploymentID `json:"aliases"`
	Sessions []model.BroadcastSession                  `json:"sessions"`
}

type RecoveryResult struct {
	AliasesApplied  int                        `json:"aliases_applied"`
	SessionsStarted []aisaton.RecoveredSession `json:"sessions_started"`
	SenderStarted   bool                       `json:"sender_started"`
}

type RecoveryCoordinator struct {
	mu       sync.Mutex
	aliases  *beacon.AliasBook
	sessions *aisaton.RecoveryQueue
	sender   *backhaul.Sender
}

func NewRecoveryCoordinator(aliases *beacon.AliasBook, sessions *aisaton.RecoveryQueue, sender *backhaul.Sender) *RecoveryCoordinator {
	return &RecoveryCoordinator{aliases: aliases, sessions: sessions, sender: sender}
}

func (coordinator *RecoveryCoordinator) Recover(input RecoveryInput) (RecoveryResult, error) {
	coordinator.mu.Lock()
	defer coordinator.mu.Unlock()
	for _, session := range input.Sessions {
		if err := coordinator.sessions.Queue(session); err != nil {
			return RecoveryResult{}, fmt.Errorf("queue AIS recovery: %w", err)
		}
	}
	started := coordinator.sessions.Start(func(id model.DeploymentID) model.DeploymentID { return id })
	for oldID, currentID := range input.Aliases {
		if err := coordinator.aliases.Put(oldID, currentID); err != nil {
			return RecoveryResult{}, fmt.Errorf("restore deployment alias: %w", err)
		}
	}
	for _, session := range started {
		if !session.Verified {
			return RecoveryResult{}, fmt.Errorf("AIS session deployment alias is unresolved")
		}
	}
	coordinator.sender.Start()
	return RecoveryResult{AliasesApplied: len(input.Aliases), SessionsStarted: started, SenderStarted: coordinator.sender.Started()}, nil
}

func (coordinator *RecoveryCoordinator) Ready() bool {
	coordinator.mu.Lock()
	ready := coordinator.sessions.Pending() == 0 && coordinator.sender.Started()
	coordinator.mu.Unlock()
	return ready
}
