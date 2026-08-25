package flash

import (
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/wyw14/cry-124/internal/model"
)

type ProgramStore struct {
	mu       sync.RWMutex
	programs map[model.RevisionID]model.FlashProgram
	active   map[string]model.RevisionID
	next     map[string]uint64
}

func NewProgramStore() *ProgramStore {
	return &ProgramStore{programs: make(map[model.RevisionID]model.FlashProgram), active: make(map[string]model.RevisionID), next: make(map[string]uint64)}
}

func (store *ProgramStore) Stage(name string, period, on time.Duration, intensity int) (model.FlashProgram, error) {
	if name == "" || period <= 0 || on <= 0 || on >= period {
		return model.FlashProgram{}, fmt.Errorf("program name and valid period are required")
	}
	if intensity < 0 || intensity > 100 {
		return model.FlashProgram{}, fmt.Errorf("program intensity is outside range")
	}
	store.mu.Lock()
	store.next[name]++
	program := model.FlashProgram{
		ID: model.NewRevisionID(), Name: name, Period: period, On: on, Intensity: intensity,
		State: model.ProgramStaged, Generation: store.next[name],
	}
	store.programs[program.ID] = program
	store.mu.Unlock()
	return program, nil
}

func (store *ProgramStore) Arm(programID model.RevisionID, snapshot model.ClockSnapshot) (model.FlashProgram, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	program, ok := store.programs[programID]
	if !ok {
		return model.FlashProgram{}, fmt.Errorf("program %s not found", programID)
	}
	if snapshot.Revision == "" {
		return model.FlashProgram{}, fmt.Errorf("clock snapshot is required")
	}
	program.Clock = snapshot
	program.State = model.ProgramArmed
	store.programs[programID] = program
	return program, nil
}

func (store *ProgramStore) Activate(groupID string, programID model.RevisionID, at time.Time) (model.FlashProgram, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	program, ok := store.programs[programID]
	if !ok || program.State != model.ProgramArmed {
		return model.FlashProgram{}, fmt.Errorf("program is not armed")
	}
	if priorID := store.active[groupID]; priorID != "" && priorID != programID {
		prior := store.programs[priorID]
		prior.State = model.ProgramSuperseded
		store.programs[priorID] = prior
	}
	program.State = model.ProgramActive
	program.ActivatedAt = at.UTC()
	store.programs[programID] = program
	store.active[groupID] = programID
	return program, nil
}

func (store *ProgramStore) Get(programID model.RevisionID) (model.FlashProgram, bool) {
	store.mu.RLock()
	program, ok := store.programs[programID]
	store.mu.RUnlock()
	return program, ok
}

func (store *ProgramStore) List() []model.FlashProgram {
	store.mu.RLock()
	items := make([]model.FlashProgram, 0, len(store.programs))
	for _, program := range store.programs {
		items = append(items, program)
	}
	store.mu.RUnlock()
	sort.Slice(items, func(i, j int) bool { return items[i].Generation < items[j].Generation })
	return items
}
