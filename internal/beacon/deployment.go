package beacon

import (
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/wyw14/cry-124/internal/model"
)

type DeploymentRegistry struct {
	mu      sync.RWMutex
	beacons map[model.BeaconID]model.Beacon
	current map[model.BeaconID]model.Deployment
	history map[model.BeaconID][]model.Deployment
	aliases map[model.DeploymentID]model.DeploymentID
}

func NewDeploymentRegistry() *DeploymentRegistry {
	return &DeploymentRegistry{
		beacons: make(map[model.BeaconID]model.Beacon), current: make(map[model.BeaconID]model.Deployment),
		history: make(map[model.BeaconID][]model.Deployment), aliases: make(map[model.DeploymentID]model.DeploymentID),
	}
}

func (registry *DeploymentRegistry) Register(name, waterway, device string, anchor model.Anchor, at time.Time) (model.Beacon, model.Deployment, error) {
	if name == "" || waterway == "" || device == "" {
		return model.Beacon{}, model.Deployment{}, fmt.Errorf("name, waterway and device are required")
	}
	beaconID := model.NewBeaconID()
	deployment := model.Deployment{
		ID: model.NewDeploymentID(), BeaconID: beaconID, Epoch: 1, State: model.DeploymentActive,
		DeviceIdentity: device, Anchor: anchor, ActivatedAt: at.UTC(),
	}
	beacon := model.Beacon{ID: beaconID, Name: name, Waterway: waterway, CurrentDeployment: deployment.ID, Mode: "operational", UpdatedAt: at.UTC()}
	registry.mu.Lock()
	registry.beacons[beaconID] = beacon
	registry.current[beaconID] = deployment
	registry.history[beaconID] = []model.Deployment{deployment}
	registry.mu.Unlock()
	return beacon, deployment, nil
}

func (registry *DeploymentRegistry) Redeploy(beaconID model.BeaconID, device string, anchor model.Anchor, at time.Time) (model.Deployment, error) {
	registry.mu.Lock()
	defer registry.mu.Unlock()
	prior, ok := registry.current[beaconID]
	if !ok {
		return model.Deployment{}, fmt.Errorf("beacon %s not found", beaconID)
	}
	prior.State = model.DeploymentRecovered
	registry.replaceHistory(prior)
	next := model.Deployment{
		ID: model.NewDeploymentID(), BeaconID: beaconID, Epoch: prior.Epoch + 1, State: model.DeploymentActive,
		DeviceIdentity: device, Anchor: anchor, ActivatedAt: at.UTC(),
	}
	registry.current[beaconID] = next
	registry.history[beaconID] = append(registry.history[beaconID], next)
	beacon := registry.beacons[beaconID]
	beacon.CurrentDeployment = next.ID
	beacon.UpdatedAt = at.UTC()
	registry.beacons[beaconID] = beacon
	return next, nil
}

func (registry *DeploymentRegistry) replaceHistory(deployment model.Deployment) {
	items := registry.history[deployment.BeaconID]
	for index := range items {
		if items[index].ID == deployment.ID {
			items[index] = deployment
			return
		}
	}
}

func (registry *DeploymentRegistry) Current(beaconID model.BeaconID) (model.Deployment, bool) {
	registry.mu.RLock()
	deployment, ok := registry.current[beaconID]
	registry.mu.RUnlock()
	return deployment, ok
}

func (registry *DeploymentRegistry) ListBeacons() []model.Beacon {
	registry.mu.RLock()
	items := make([]model.Beacon, 0, len(registry.beacons))
	for _, beacon := range registry.beacons {
		items = append(items, beacon)
	}
	registry.mu.RUnlock()
	sort.Slice(items, func(i, j int) bool { return items[i].ID < items[j].ID })
	return items
}
