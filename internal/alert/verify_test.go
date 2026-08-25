package alert

import (
	"testing"
	"time"

	"github.com/wyw14/cry-124/internal/aisaton"
	"github.com/wyw14/cry-124/internal/beacon"
	"github.com/wyw14/cry-124/internal/model"
	"github.com/wyw14/cry-124/internal/position"
)

func TestPriorDeploymentPositionCannotReopenCurrentDriftAlert(t *testing.T) {
	at := time.Unix(300, 0)
	registry := beacon.NewDeploymentRegistry()
	_, oldDeployment, err := registry.Register("float-1", "channel-a", "device-old", model.Anchor{Latitude: 0, Longitude: 0, RadiusM: 100, Revision: model.NewRevisionID()}, at)
	if err != nil {
		t.Fatal(err)
	}
	newDeployment, err := registry.Redeploy(oldDeployment.BeaconID, "device-new", model.Anchor{Latitude: 10, Longitude: 10, RadiusM: 100, Revision: model.NewRevisionID()}, at.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	ingester := position.NewIngester(registry)
	observation := model.PositionObservation{ID: model.NewEventID(), BeaconID: oldDeployment.BeaconID, DeploymentID: oldDeployment.ID, DeploymentEpoch: oldDeployment.Epoch, Latitude: 0, Longitude: 0, AccuracyM: 2, CapturedAt: at.Add(30 * time.Minute)}
	result, err := ingester.Ingest(observation, at.Add(2*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	lifecycle := NewLifecycle()
	warnings := aisaton.NewWarningPublisher()
	service := NewDriftService(lifecycle, warnings)
	alertValue, changed, err := service.Apply(result, at.Add(2*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if result.Current || result.Drifting || changed || alertValue.ID != "" || len(warnings.Active()) != 0 {
		t.Fatalf("old deployment observation affected current deployment %s: result=%+v alert=%+v", newDeployment.ID, result, alertValue)
	}
}
