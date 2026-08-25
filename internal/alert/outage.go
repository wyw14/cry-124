package alert

import (
	"fmt"
	"sync"
	"time"

	"github.com/wyw14/cry-124/internal/model"
)

type OutageService struct {
	mu        sync.Mutex
	lifecycle *Lifecycle
	byBeacon  map[model.BeaconID]model.EventID
}

func NewOutageService(lifecycle *Lifecycle) *OutageService {
	return &OutageService{lifecycle: lifecycle, byBeacon: make(map[model.BeaconID]model.EventID)}
}

func (service *OutageService) LampFailure(beaconID model.BeaconID, deploymentID model.DeploymentID, detail string, at time.Time) (model.Alert, error) {
	if detail == "" {
		detail = "lamp feedback did not confirm target intensity"
	}
	alertValue, _, err := service.lifecycle.Open(beaconID, deploymentID, "lamp_outage", detail, at)
	if err != nil {
		return model.Alert{}, err
	}
	if alertValue.State == model.AlertSuspected {
		alertValue, err = service.lifecycle.Transition(alertValue.ID, model.AlertConfirmed, detail, at)
		if err != nil {
			return model.Alert{}, err
		}
	}
	service.mu.Lock()
	service.byBeacon[beaconID] = alertValue.ID
	service.mu.Unlock()
	return alertValue, nil
}

func (service *OutageService) PowerPlan(plan model.PowerPlan) error {
	if plan.BeaconID == "" {
		return fmt.Errorf("power plan beacon is required")
	}
	if plan.Mode != model.PowerDark && plan.Mode != model.PowerCritical {
		return nil
	}
	_, err := service.LampFailure(plan.BeaconID, model.DeploymentID(plan.BeaconID), "power plan limits navigation light", plan.UpdatedAt)
	return err
}

func (service *OutageService) Recover(beaconID model.BeaconID, at time.Time) (model.Alert, bool, error) {
	service.mu.Lock()
	id, ok := service.byBeacon[beaconID]
	service.mu.Unlock()
	if !ok {
		return model.Alert{}, false, nil
	}
	updated, err := service.lifecycle.Transition(id, model.AlertRecovered, "lamp output confirmed", at)
	return updated, err == nil, err
}

func (service *OutageService) Current(beaconID model.BeaconID) (model.Alert, bool) {
	service.mu.Lock()
	id, ok := service.byBeacon[beaconID]
	service.mu.Unlock()
	if !ok {
		return model.Alert{}, false
	}
	return service.lifecycle.Get(id)
}
