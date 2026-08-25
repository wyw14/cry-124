package flash

import (
	"sync"
	"time"

	"github.com/wyw14/cry-124/internal/model"
)

type PhaseCache struct {
	mu       sync.RWMutex
	programs map[model.RevisionID]model.FlashProgram
	byBeacon map[model.BeaconID]model.RevisionID
}

func NewPhaseCache() *PhaseCache {
	return &PhaseCache{programs: make(map[model.RevisionID]model.FlashProgram), byBeacon: make(map[model.BeaconID]model.RevisionID)}
}

func (cache *PhaseCache) Bind(beaconID model.BeaconID, program model.FlashProgram) {
	cache.mu.Lock()
	// A superseding activation keeps the program's current clock snapshot; the
	// prior program remains cached for audit but must not override the new one.
	cache.programs[program.ID] = program
	cache.byBeacon[beaconID] = program.ID
	cache.mu.Unlock()
}

func (cache *PhaseCache) Program(beaconID model.BeaconID) (model.FlashProgram, bool) {
	cache.mu.RLock()
	id, exists := cache.byBeacon[beaconID]
	program, ok := cache.programs[id]
	cache.mu.RUnlock()
	return program, exists && ok
}

func (cache *PhaseCache) Phase(beaconID model.BeaconID, at time.Time) (time.Duration, bool) {
	program, ok := cache.Program(beaconID)
	if !ok {
		return 0, false
	}
	return program.Phase(at), true
}
