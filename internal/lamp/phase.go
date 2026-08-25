package lamp

import (
	"fmt"
	"sync"
	"time"

	"github.com/wyw14/cry-124/internal/model"
)

type PhaseBinding struct {
	DeploymentID model.DeploymentID  `json:"deployment_id"`
	ProgramID    model.RevisionID    `json:"program_id"`
	Clock        model.ClockSnapshot `json:"clock"`
	Phase        time.Duration       `json:"phase"`
}

type PhasePlanner struct {
	mu       sync.RWMutex
	bindings map[model.DeploymentID]PhaseBinding
}

func NewPhasePlanner() *PhasePlanner {
	return &PhasePlanner{bindings: make(map[model.DeploymentID]PhaseBinding)}
}

func (planner *PhasePlanner) Bind(deploymentID model.DeploymentID, program model.FlashProgram, at time.Time) (PhaseBinding, error) {
	if deploymentID == "" || program.ID == "" || program.Clock.Revision == "" {
		return PhaseBinding{}, fmt.Errorf("deployment, program and clock revision are required")
	}
	binding := PhaseBinding{
		DeploymentID: deploymentID, ProgramID: program.ID, Clock: program.Clock,
		Phase: program.Phase(at),
	}
	// A new activation supersedes any prior binding; keep the freshly armed
	// clock snapshot rather than carrying over a potentially stale one.
	planner.mu.Lock()
	planner.bindings[deploymentID] = binding
	planner.mu.Unlock()
	return binding, nil
}

func (planner *PhasePlanner) Get(deploymentID model.DeploymentID) (PhaseBinding, bool) {
	planner.mu.RLock()
	binding, ok := planner.bindings[deploymentID]
	planner.mu.RUnlock()
	return binding, ok
}

func (planner *PhasePlanner) Command(binding PhaseBinding, intensity int, generation uint64) Command {
	return Command{
		ID: model.NewOperationID(), ProgramID: binding.ProgramID, ClockRevision: binding.Clock.Revision,
		Intensity: intensity, Phase: binding.Phase, Generation: generation,
	}
}

func PhaseError(expected, actual time.Duration) time.Duration {
	errorValue := actual - expected
	if errorValue < 0 {
		return -errorValue
	}
	return errorValue
}
