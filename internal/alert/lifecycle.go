package alert

import (
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/wyw14/cry-124/internal/model"
)

type Lifecycle struct {
	mu         sync.RWMutex
	alerts     map[model.EventID]model.Alert
	byResource map[string]model.EventID
}

func NewLifecycle() *Lifecycle {
	return &Lifecycle{alerts: make(map[model.EventID]model.Alert), byResource: make(map[string]model.EventID)}
}

func resourceKey(deploymentID model.DeploymentID, kind string) string {
	return string(deploymentID) + ":" + kind
}

func (lifecycle *Lifecycle) Open(beaconID model.BeaconID, deploymentID model.DeploymentID, kind, detail string, at time.Time) (model.Alert, bool, error) {
	if beaconID == "" || deploymentID == "" || kind == "" {
		return model.Alert{}, false, fmt.Errorf("beacon, deployment and alert kind are required")
	}
	lifecycle.mu.Lock()
	defer lifecycle.mu.Unlock()
	key := resourceKey(deploymentID, kind)
	if id, exists := lifecycle.byResource[key]; exists {
		current := lifecycle.alerts[id]
		if current.State != model.AlertClosed && current.State != model.AlertRecovered {
			current.Detail = detail
			current.UpdatedAt = at.UTC()
			lifecycle.alerts[id] = current
			return current, true, nil
		}
	}
	alertValue := model.Alert{
		ID: model.NewEventID(), BeaconID: beaconID, DeploymentID: deploymentID,
		Kind: kind, State: model.AlertSuspected, Detail: detail, Generation: 1, UpdatedAt: at.UTC(),
	}
	lifecycle.alerts[alertValue.ID] = alertValue
	lifecycle.byResource[key] = alertValue.ID
	return alertValue, false, nil
}

func (lifecycle *Lifecycle) Transition(id model.EventID, state model.AlertState, detail string, at time.Time) (model.Alert, error) {
	lifecycle.mu.Lock()
	defer lifecycle.mu.Unlock()
	alertValue, ok := lifecycle.alerts[id]
	if !ok {
		return model.Alert{}, fmt.Errorf("alert %s not found", id)
	}
	if !allowedTransition(alertValue.State, state) {
		return alertValue, fmt.Errorf("alert transition %s to %s is not allowed", alertValue.State, state)
	}
	alertValue.State = state
	alertValue.Detail = detail
	alertValue.UpdatedAt = at.UTC()
	lifecycle.alerts[id] = alertValue
	return alertValue, nil
}

func allowedTransition(from, to model.AlertState) bool {
	allowed := map[model.AlertState][]model.AlertState{
		model.AlertSuspected: {model.AlertConfirmed, model.AlertRecovered, model.AlertClosed},
		model.AlertConfirmed: {model.AlertWarning, model.AlertRecovered, model.AlertClosed},
		model.AlertWarning:   {model.AlertRecovered, model.AlertClosed},
		model.AlertRecovered: {model.AlertClosed},
	}
	for _, state := range allowed[from] {
		if state == to {
			return true
		}
	}
	return false
}

func (lifecycle *Lifecycle) List() []model.Alert {
	lifecycle.mu.RLock()
	items := make([]model.Alert, 0, len(lifecycle.alerts))
	for _, alertValue := range lifecycle.alerts {
		items = append(items, alertValue)
	}
	lifecycle.mu.RUnlock()
	sort.Slice(items, func(i, j int) bool { return items[i].UpdatedAt.After(items[j].UpdatedAt) })
	return items
}

func (lifecycle *Lifecycle) Get(id model.EventID) (model.Alert, bool) {
	lifecycle.mu.RLock()
	alertValue, ok := lifecycle.alerts[id]
	lifecycle.mu.RUnlock()
	return alertValue, ok
}
