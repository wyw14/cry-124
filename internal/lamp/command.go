package lamp

import (
	"fmt"
	"sync"
	"time"

	"github.com/wyw14/cry-124/internal/model"
)

type Command struct {
	ID            model.OperationID `json:"id"`
	ProgramID     model.RevisionID  `json:"program_id"`
	ClockRevision model.RevisionID  `json:"clock_revision"`
	Intensity     int               `json:"intensity"`
	Phase         time.Duration     `json:"phase"`
	Generation    uint64            `json:"generation"`
}

func (command Command) Validate() error {
	if command.ID == "" || command.ProgramID == "" || command.ClockRevision == "" {
		return fmt.Errorf("command, program and clock identities are required")
	}
	if command.Intensity < 0 || command.Intensity > 100 {
		return fmt.Errorf("intensity must be between zero and one hundred")
	}
	return nil
}

type CommandBook struct {
	mu      sync.RWMutex
	latest  map[model.DeploymentID]Command
	history map[model.DeploymentID][]Command
}

func NewCommandBook() *CommandBook {
	return &CommandBook{latest: make(map[model.DeploymentID]Command), history: make(map[model.DeploymentID][]Command)}
}

func (book *CommandBook) Record(deploymentID model.DeploymentID, command Command) error {
	if err := command.Validate(); err != nil {
		return err
	}
	book.mu.Lock()
	current := book.latest[deploymentID]
	if command.Generation >= current.Generation {
		book.latest[deploymentID] = command
	}
	book.history[deploymentID] = append(book.history[deploymentID], command)
	book.mu.Unlock()
	return nil
}

func (book *CommandBook) Latest(deploymentID model.DeploymentID) (Command, bool) {
	book.mu.RLock()
	command, ok := book.latest[deploymentID]
	book.mu.RUnlock()
	return command, ok
}

func (book *CommandBook) History(deploymentID model.DeploymentID) []Command {
	book.mu.RLock()
	items := append([]Command(nil), book.history[deploymentID]...)
	book.mu.RUnlock()
	return items
}
