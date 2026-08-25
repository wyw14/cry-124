package flash

import (
	"testing"
	"time"

	"github.com/wyw14/cry-124/internal/lamp"
	"github.com/wyw14/cry-124/internal/model"
)

func TestNewFlashActivationUsesPostResyncClockSnapshot(t *testing.T) {
	beaconID := model.BeaconID("beacon-clock")
	deploymentID := model.DeploymentID("deployment-clock")
	oldClock := model.ClockSnapshot{Revision: model.NewRevisionID(), Instant: time.Unix(600, 0), Offset: 420 * time.Millisecond, Source: "holdover"}
	newClock := model.ClockSnapshot{Revision: model.NewRevisionID(), Instant: time.Unix(7200, 0), Offset: 5 * time.Millisecond, Source: "gnss"}
	oldProgram := model.FlashProgram{ID: model.NewRevisionID(), Name: "old", Period: time.Second, On: 100 * time.Millisecond, Clock: oldClock, Generation: 1}
	newProgram := model.FlashProgram{ID: model.NewRevisionID(), Name: "new", Period: time.Second, On: 100 * time.Millisecond, Clock: newClock, Generation: 2}
	cache := NewPhaseCache()
	cache.Bind(beaconID, oldProgram)
	cache.Bind(beaconID, newProgram)
	selected, ok := cache.Program(beaconID)
	if !ok || selected.Clock.Revision != newClock.Revision {
		t.Fatalf("new program retained pre-resync clock: %+v", selected.Clock)
	}
	planner := lamp.NewPhasePlanner()
	if _, err := planner.Bind(deploymentID, oldProgram, oldClock.Instant); err != nil {
		t.Fatal(err)
	}
	binding, err := planner.Bind(deploymentID, newProgram, newClock.Instant)
	if err != nil {
		t.Fatal(err)
	}
	if binding.Clock.Revision != newClock.Revision {
		t.Fatalf("lamp phase retained pre-resync clock: %+v", binding.Clock)
	}
}
