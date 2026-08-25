package beacon

import (
	"sort"
	"sync"

	"github.com/wyw14/cry-124/internal/model"
)

type DeploymentHistory struct {
	mu    sync.RWMutex
	items map[model.BeaconID][]model.Deployment
}

func NewDeploymentHistory() *DeploymentHistory {
	return &DeploymentHistory{items: make(map[model.BeaconID][]model.Deployment)}
}

func (history *DeploymentHistory) Record(deployment model.Deployment) {
	history.mu.Lock()
	items := history.items[deployment.BeaconID]
	replaced := false
	for index := range items {
		if items[index].ID == deployment.ID {
			items[index] = deployment
			replaced = true
			break
		}
	}
	if !replaced {
		items = append(items, deployment)
	}
	sort.Slice(items, func(i, j int) bool { return items[i].Epoch < items[j].Epoch })
	history.items[deployment.BeaconID] = items
	history.mu.Unlock()
}

func (history *DeploymentHistory) ForBeacon(beaconID model.BeaconID) []model.Deployment {
	history.mu.RLock()
	items := append([]model.Deployment(nil), history.items[beaconID]...)
	history.mu.RUnlock()
	return items
}

func (history *DeploymentHistory) Find(deploymentID model.DeploymentID) (model.Deployment, bool) {
	history.mu.RLock()
	defer history.mu.RUnlock()
	for _, items := range history.items {
		for _, deployment := range items {
			if deployment.ID == deploymentID {
				return deployment, true
			}
		}
	}
	return model.Deployment{}, false
}

func (history *DeploymentHistory) All() []model.Deployment {
	history.mu.RLock()
	items := make([]model.Deployment, 0)
	for _, records := range history.items {
		items = append(items, records...)
	}
	history.mu.RUnlock()
	sort.Slice(items, func(i, j int) bool {
		if items[i].BeaconID == items[j].BeaconID {
			return items[i].Epoch < items[j].Epoch
		}
		return items[i].BeaconID < items[j].BeaconID
	})
	return items
}
