package position

import (
	"testing"
	"time"

	"github.com/wyw14/cry-124/internal/model"
)

// stubLookup is a minimal DeploymentLookup that hands back whatever current
// deployment the test wants to expose for a beacon.
type stubLookup struct {
	current map[model.BeaconID]model.Deployment
}

func (lookup *stubLookup) Current(beaconID model.BeaconID) (model.Deployment, bool) {
	deployment, ok := lookup.current[beaconID]
	return deployment, ok
}

// TestIngestBackfilledObservationDoesNotDriftCurrentAnchor reproduces the
// cross-generation pollution bug: after a beacon is recovered and redeployed
// to a new anchor, an offline terminal backfills a position captured against
// the *prior* deployment. That stale observation must stay in the old
// deployment's history and never be judged against the new anchor, otherwise
// the system would re-flag the freshly deployed beacon as drifting and
// republish the AIS warning that was just closed.
func TestIngestBackfilledObservationDoesNotDriftCurrentAnchor(t *testing.T) {
	const beaconID model.BeaconID = "beacon-1"
	now := time.Date(2026, time.August, 25, 12, 0, 0, 0, time.UTC)

	// The new (current) deployment lives right on its new anchor with a 75m radius.
	newDeployment := model.Deployment{
		ID: "deployment-new", BeaconID: beaconID, Epoch: 2, State: model.DeploymentActive,
		Anchor:      model.Anchor{Latitude: 32.0, Longitude: 121.0, RadiusM: 75},
		ActivatedAt: now,
	}
	lookup := &stubLookup{current: map[model.BeaconID]model.Deployment{beaconID: newDeployment}}
	ingester := NewIngester(lookup)

	// Live report from the new anchor: should read as current and not drifting.
	live := model.PositionObservation{
		BeaconID: beaconID, DeploymentID: newDeployment.ID, DeploymentEpoch: newDeployment.Epoch,
		Latitude: 32.0005, Longitude: 121.0005, AccuracyM: 5, CapturedAt: now,
	}
	liveResult, err := ingester.Ingest(live, now)
	if err != nil {
		t.Fatalf("ingest live observation: %v", err)
	}
	if !liveResult.Current {
		t.Fatalf("live observation should be current, got Current=false")
	}
	if liveResult.Drifting {
		t.Fatalf("live observation on the anchor should not drift, got distance=%.1fm", liveResult.DistanceM)
	}

	// Backfilled report captured *before* the redeploy, still tagged with the
	// prior deployment id/epoch and sitting 2km from the new anchor. This is the
	// offline-terminal replay that previously poisoned the current anchor.
	stale := model.PositionObservation{
		BeaconID: beaconID, DeploymentID: "deployment-old", DeploymentEpoch: 1,
		Latitude: 31.98, Longitude: 120.98, AccuracyM: 5, CapturedAt: now.Add(-2 * time.Hour),
	}
	staleResult, err := ingester.Ingest(stale, now)
	if err != nil {
		t.Fatalf("ingest backfilled observation: %v", err)
	}
	if staleResult.Current {
		t.Fatalf("backfilled prior-generation observation must not be current, got Current=true")
	}
	if staleResult.Drifting {
		t.Fatalf("backfilled prior-generation observation must not drift the current anchor, got Drifting=true")
	}

	// The stale coordinate must remain attached to the old deployment history,
	// not bleed into the new deployment's track.
	if got := ingester.History("deployment-old"); len(got) != 1 || got[0].DeploymentID != "deployment-old" {
		t.Fatalf("stale observation should live in old deployment history, got %+v", got)
	}
	// The new deployment's history must contain only the live report, never the
	// backfilled stale coordinate from the prior generation.
	if got := ingester.History(newDeployment.ID); len(got) != 1 {
		t.Fatalf("new deployment history must hold only the live observation, got %+v", got)
	} else if got[0].Latitude != live.Latitude || got[0].Longitude != live.Longitude {
		t.Fatalf("new deployment history must not hold the backfilled coordinate, got %+v", got[0])
	}

	// The live "current" position for the beacon must still point at the on-anchor
	// observation, not be overwritten by the older captured time of the stale one.
	latest, ok := ingester.Latest(beaconID)
	if !ok || latest.Latitude != live.Latitude || latest.Longitude != live.Longitude {
		t.Fatalf("current position must remain the live observation, got %+v ok=%v", latest, ok)
	}
}

// TestIngestCurrentGenerationDriftStillDetected guards against over-correcting
// the pollution fix: a genuine drift on the current deployment generation must
// still be reported so real drift events are not silently swallowed.
func TestIngestCurrentGenerationDriftStillDetected(t *testing.T) {
	const beaconID model.BeaconID = "beacon-2"
	now := time.Date(2026, time.August, 25, 12, 0, 0, 0, time.UTC)
	deployment := model.Deployment{
		ID: "deployment-live", BeaconID: beaconID, Epoch: 3, State: model.DeploymentActive,
		Anchor:      model.Anchor{Latitude: 30.0, Longitude: 120.0, RadiusM: 75},
		ActivatedAt: now,
	}
	ingester := NewIngester(&stubLookup{current: map[model.BeaconID]model.Deployment{beaconID: deployment}})

	// ~300m off the anchor, well outside the 75m radius, but tagged to the
	// current generation: this is a real drift and must surface as such.
	drift := model.PositionObservation{
		BeaconID: beaconID, DeploymentID: deployment.ID, DeploymentEpoch: deployment.Epoch,
		Latitude: 30.003, Longitude: 120.003, AccuracyM: 5, CapturedAt: now,
	}
	result, err := ingester.Ingest(drift, now)
	if err != nil {
		t.Fatalf("ingest drifting observation: %v", err)
	}
	if !result.Current {
		t.Fatalf("current-generation observation should be current, got Current=false")
	}
	if !result.Drifting {
		t.Fatalf("current-generation observation off the anchor should drift, got distance=%.1fm radius=%.0fm", result.DistanceM, deployment.Anchor.RadiusM)
	}
}
