package alert

import (
	"fmt"
	"time"

	"github.com/wyw14/cry-124/internal/aisaton"
	"github.com/wyw14/cry-124/internal/model"
	"github.com/wyw14/cry-124/internal/position"
)

type DriftService struct {
	lifecycle *Lifecycle
	warnings  *aisaton.WarningPublisher
}

func NewDriftService(lifecycle *Lifecycle, warnings *aisaton.WarningPublisher) *DriftService {
	return &DriftService{lifecycle: lifecycle, warnings: warnings}
}

func (service *DriftService) Apply(result position.IngestResult, at time.Time) (model.Alert, bool, error) {
	observation := result.Observation
	if !result.Current {
		return model.Alert{}, false, nil
	}
	if !result.Drifting {
		return service.recover(observation, at)
	}
	detail := fmt.Sprintf("anchor displacement %.1fm", result.DistanceM)
	alertValue, existing, err := service.lifecycle.Open(observation.BeaconID, observation.DeploymentID, "drift", detail, at)
	if err != nil {
		return model.Alert{}, false, err
	}
	if alertValue.State == model.AlertSuspected {
		alertValue, err = service.lifecycle.Transition(alertValue.ID, model.AlertConfirmed, detail, at)
		if err != nil {
			return model.Alert{}, false, err
		}
	}
	if alertValue.State == model.AlertConfirmed {
		alertValue, err = service.lifecycle.Transition(alertValue.ID, model.AlertWarning, detail, at)
		if err != nil {
			return model.Alert{}, false, err
		}
	}
	if _, err := service.warnings.Publish(alertValue, "navigation mark outside anchor radius", at); err != nil {
		return model.Alert{}, false, err
	}
	return alertValue, existing, nil
}

func (service *DriftService) recover(observation model.PositionObservation, at time.Time) (model.Alert, bool, error) {
	for _, alertValue := range service.lifecycle.List() {
		if alertValue.DeploymentID != observation.DeploymentID || alertValue.Kind != "drift" {
			continue
		}
		if alertValue.State == model.AlertRecovered || alertValue.State == model.AlertClosed {
			return alertValue, false, nil
		}
		updated, err := service.lifecycle.Transition(alertValue.ID, model.AlertRecovered, "position returned inside anchor radius", at)
		if err != nil {
			return model.Alert{}, false, err
		}
		service.warnings.Withdraw(alertValue.ID, at)
		return updated, true, nil
	}
	return model.Alert{}, false, nil
}

func (service *DriftService) ActiveWarnings() []aisaton.Warning {
	return service.warnings.Active()
}
