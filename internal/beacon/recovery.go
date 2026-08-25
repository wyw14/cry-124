package beacon

import (
	"fmt"
	"sort"
	"sync"

	"github.com/wyw14/cry-124/internal/model"
)

type RecoveryPlan struct {
	Deployments []model.Deployment                        `json:"deployments"`
	Aliases     map[model.DeploymentID]model.DeploymentID `json:"aliases"`
	States      []RuntimeState                            `json:"states"`
}

type AliasBook struct {
	mu      sync.RWMutex
	aliases map[model.DeploymentID]model.DeploymentID
}

func NewAliasBook() *AliasBook {
	return &AliasBook{aliases: make(map[model.DeploymentID]model.DeploymentID)}
}

func (book *AliasBook) Put(oldID, currentID model.DeploymentID) error {
	if oldID == "" || currentID == "" || oldID == currentID {
		return fmt.Errorf("distinct old and current deployment ids are required")
	}
	book.mu.Lock()
	book.aliases[oldID] = currentID
	book.mu.Unlock()
	return nil
}

func (book *AliasBook) Resolve(id model.DeploymentID) model.DeploymentID {
	book.mu.RLock()
	defer book.mu.RUnlock()
	seen := make(map[model.DeploymentID]bool)
	for !seen[id] {
		seen[id] = true
		next, ok := book.aliases[id]
		if !ok {
			return id
		}
		id = next
	}
	return id
}

func (book *AliasBook) Snapshot() map[model.DeploymentID]model.DeploymentID {
	book.mu.RLock()
	result := make(map[model.DeploymentID]model.DeploymentID, len(book.aliases))
	for key, value := range book.aliases {
		result[key] = value
	}
	book.mu.RUnlock()
	return result
}

func BuildRecoveryPlan(deployments []model.Deployment, aliases map[model.DeploymentID]model.DeploymentID, states []RuntimeState) RecoveryPlan {
	copyDeployments := append([]model.Deployment(nil), deployments...)
	copyStates := append([]RuntimeState(nil), states...)
	sort.Slice(copyDeployments, func(i, j int) bool { return copyDeployments[i].Epoch < copyDeployments[j].Epoch })
	sort.Slice(copyStates, func(i, j int) bool { return copyStates[i].BeaconID < copyStates[j].BeaconID })
	copyAliases := make(map[model.DeploymentID]model.DeploymentID, len(aliases))
	for key, value := range aliases {
		copyAliases[key] = value
	}
	return RecoveryPlan{Deployments: copyDeployments, Aliases: copyAliases, States: copyStates}
}
