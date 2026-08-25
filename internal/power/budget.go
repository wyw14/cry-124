package power

import (
	"fmt"
	"sync"
	"time"

	"github.com/wyw14/cry-124/internal/model"
)

type LoadRequest struct {
	Name      string  `json:"name"`
	Requested float64 `json:"requested"`
	Minimum   float64 `json:"minimum"`
	Priority  int     `json:"priority"`
}

type LoadGrant struct {
	Name    string  `json:"name"`
	Granted float64 `json:"granted"`
	Limited bool    `json:"limited"`
}

type Budget struct {
	Revision  model.RevisionID `json:"revision"`
	Available float64          `json:"available"`
	Grants    []LoadGrant      `json:"grants"`
	CreatedAt time.Time        `json:"created_at"`
}

type BudgetStore struct {
	mu     sync.RWMutex
	latest map[model.BeaconID]Budget
}

func NewBudgetStore() *BudgetStore {
	return &BudgetStore{latest: make(map[model.BeaconID]Budget)}
}

func Allocate(available float64, requests []LoadRequest, at time.Time) (Budget, error) {
	if available < 0 {
		return Budget{}, fmt.Errorf("available power cannot be negative")
	}
	ordered := append([]LoadRequest(nil), requests...)
	for i := 0; i < len(ordered); i++ {
		for j := i + 1; j < len(ordered); j++ {
			if ordered[j].Priority < ordered[i].Priority {
				ordered[i], ordered[j] = ordered[j], ordered[i]
			}
		}
	}
	remaining := available
	grants := make([]LoadGrant, 0, len(ordered))
	for _, request := range ordered {
		grant := request.Requested
		if grant > remaining {
			grant = remaining
		}
		if grant < request.Minimum {
			grant = 0
		}
		grants = append(grants, LoadGrant{Name: request.Name, Granted: grant, Limited: grant < request.Requested})
		remaining -= grant
	}
	return Budget{Revision: model.NewRevisionID(), Available: available, Grants: grants, CreatedAt: at.UTC()}, nil
}

func (store *BudgetStore) Save(beaconID model.BeaconID, budget Budget) {
	store.mu.Lock()
	budget.Grants = append([]LoadGrant(nil), budget.Grants...)
	store.latest[beaconID] = budget
	store.mu.Unlock()
}

func (store *BudgetStore) Get(beaconID model.BeaconID) (Budget, bool) {
	store.mu.RLock()
	budget, ok := store.latest[beaconID]
	store.mu.RUnlock()
	budget.Grants = append([]LoadGrant(nil), budget.Grants...)
	return budget, ok
}
