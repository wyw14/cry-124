package position

import (
	"fmt"
	"sync"
	"time"

	"github.com/wyw14/cry-124/internal/model"
)

type DeploymentLookup interface {
	Current(model.BeaconID) (model.Deployment, bool)
}

type IngestResult struct {
	Observation model.PositionObservation `json:"observation"`
	Current     bool                      `json:"current"`
	DistanceM   float64                   `json:"distance_m"`
	Drifting    bool                      `json:"drifting"`
}

type Ingester struct {
	mu      sync.RWMutex
	lookup  DeploymentLookup
	current map[model.BeaconID]model.PositionObservation
	history map[model.DeploymentID][]model.PositionObservation
}

func NewIngester(lookup DeploymentLookup) *Ingester {
	return &Ingester{
		lookup: lookup, current: make(map[model.BeaconID]model.PositionObservation),
		history: make(map[model.DeploymentID][]model.PositionObservation),
	}
}

func (ingester *Ingester) Ingest(observation model.PositionObservation, receivedAt time.Time) (IngestResult, error) {
	if observation.BeaconID == "" || observation.DeploymentID == "" {
		return IngestResult{}, fmt.Errorf("beacon and deployment are required")
	}
	deployment, ok := ingester.lookup.Current(observation.BeaconID)
	if !ok {
		return IngestResult{}, fmt.Errorf("beacon %s has no active deployment", observation.BeaconID)
	}
	observation.ReceivedAt = receivedAt.UTC()
	if observation.ID == "" {
		observation.ID = model.NewEventID()
	}
	distance := DistanceMeters(observation.Latitude, observation.Longitude, deployment.Anchor.Latitude, deployment.Anchor.Longitude)
	// An observation only governs the live anchor while it belongs to the
	// current deployment generation. Backfilled reports captured before a
	// redeploy carry the prior deployment id/epoch, so they must stay in the
	// old deployment's history instead of being judged against the new anchor.
	isCurrent := observation.SameDeployment(deployment)
	ingester.mu.Lock()
	ingester.history[observation.DeploymentID] = append(ingester.history[observation.DeploymentID], observation)
	if isCurrent {
		previous, exists := ingester.current[observation.BeaconID]
		if !exists || !observation.CapturedAt.Before(previous.CapturedAt) {
			ingester.current[observation.BeaconID] = observation
		}
	}
	ingester.mu.Unlock()
	return IngestResult{Observation: observation, Current: isCurrent, DistanceM: distance, Drifting: isCurrent && distance > deployment.Anchor.RadiusM}, nil
}

func (ingester *Ingester) Latest(beaconID model.BeaconID) (model.PositionObservation, bool) {
	ingester.mu.RLock()
	observation, ok := ingester.current[beaconID]
	ingester.mu.RUnlock()
	return observation, ok
}

func (ingester *Ingester) History(deploymentID model.DeploymentID) []model.PositionObservation {
	ingester.mu.RLock()
	items := append([]model.PositionObservation(nil), ingester.history[deploymentID]...)
	ingester.mu.RUnlock()
	return items
}
