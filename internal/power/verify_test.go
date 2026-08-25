package power

import (
	"testing"
	"time"

	"github.com/wyw14/cry-124/internal/model"
)

func TestLowPowerRecoveryUsesHysteresisAndStableWindow(t *testing.T) {
	controller, err := NewController(DefaultPolicy())
	if err != nil {
		t.Fatal(err)
	}
	beaconID := model.BeaconID("beacon-power")
	at := time.Unix(400, 0)
	plan := controller.Evaluate(model.PowerSample{BeaconID: beaconID, Battery: 0.20, ObservedAt: at})
	if plan.Mode != model.PowerConserving {
		t.Fatalf("expected conserving, got %s", plan.Mode)
	}
	for index, battery := range []float64{0.25, 0.23, 0.27, 0.25} {
		plan = controller.Evaluate(model.PowerSample{BeaconID: beaconID, Battery: battery, ObservedAt: at.Add(time.Duration(index+1) * time.Minute)})
		if plan.Mode != model.PowerConserving {
			t.Fatalf("boundary sample %.2f caused mode oscillation to %s", battery, plan.Mode)
		}
	}
	for index := 0; index < 3; index++ {
		plan = controller.Evaluate(model.PowerSample{BeaconID: beaconID, Battery: 0.35, ObservedAt: at.Add(time.Duration(index+10) * time.Minute)})
	}
	if plan.Mode != model.PowerNormal {
		t.Fatalf("stable recovery did not restore normal mode: %+v", plan)
	}
}
