package aisaton

import (
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/wyw14/cry-124/internal/model"
)

type Warning struct {
	AlertID      model.EventID      `json:"alert_id"`
	BeaconID     model.BeaconID     `json:"beacon_id"`
	DeploymentID model.DeploymentID `json:"deployment_id"`
	Text         string             `json:"text"`
	Active       bool               `json:"active"`
	UpdatedAt    time.Time          `json:"updated_at"`
}

type WarningPublisher struct {
	mu       sync.RWMutex
	warnings map[model.EventID]Warning
}

func NewWarningPublisher() *WarningPublisher {
	return &WarningPublisher{warnings: make(map[model.EventID]Warning)}
}

func (publisher *WarningPublisher) Publish(alert model.Alert, text string, at time.Time) (Warning, error) {
	if alert.ID == "" || alert.DeploymentID == "" || text == "" {
		return Warning{}, fmt.Errorf("alert, deployment and text are required")
	}
	warning := Warning{
		AlertID: alert.ID, BeaconID: alert.BeaconID, DeploymentID: alert.DeploymentID,
		Text: text, Active: true, UpdatedAt: at.UTC(),
	}
	publisher.mu.Lock()
	publisher.warnings[alert.ID] = warning
	publisher.mu.Unlock()
	return warning, nil
}

func (publisher *WarningPublisher) Withdraw(alertID model.EventID, at time.Time) bool {
	publisher.mu.Lock()
	warning, ok := publisher.warnings[alertID]
	if ok {
		warning.Active = false
		warning.UpdatedAt = at.UTC()
		publisher.warnings[alertID] = warning
	}
	publisher.mu.Unlock()
	return ok
}

func (publisher *WarningPublisher) Active() []Warning {
	publisher.mu.RLock()
	items := make([]Warning, 0)
	for _, warning := range publisher.warnings {
		if warning.Active {
			items = append(items, warning)
		}
	}
	publisher.mu.RUnlock()
	sort.Slice(items, func(i, j int) bool { return items[i].UpdatedAt.Before(items[j].UpdatedAt) })
	return items
}

func (publisher *WarningPublisher) Get(alertID model.EventID) (Warning, bool) {
	publisher.mu.RLock()
	warning, ok := publisher.warnings[alertID]
	publisher.mu.RUnlock()
	return warning, ok
}
