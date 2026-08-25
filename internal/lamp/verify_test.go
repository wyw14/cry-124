package lamp_test

import (
	"context"
	"testing"
	"time"

	"github.com/wyw14/cry-124/internal/flash"
	"github.com/wyw14/cry-124/internal/lamp"
	"github.com/wyw14/cry-124/internal/model"
	"github.com/wyw14/cry-124/internal/waterway"
)

func TestLampFeedbackTimeoutPreventsGroupCompletion(t *testing.T) {
	deployment := model.Deployment{ID: "deployment-timeout", BeaconID: "beacon-timeout", Epoch: 1, State: model.DeploymentActive}
	transport := lamp.NewMemoryTransport(time.Millisecond)
	transport.Register(deployment)
	transport.SetTimeout(deployment.ID, true)
	driver := lamp.NewDriver(transport, 50*time.Millisecond)
	activator := flash.NewActivator(driver, lamp.NewPhasePlanner(), waterway.NewReceiptLedger(), waterway.NewStatusBook())
	program := model.FlashProgram{ID: model.NewRevisionID(), Name: "night", Period: time.Second, On: 100 * time.Millisecond, Intensity: 80, Clock: model.ClockSnapshot{Revision: model.NewRevisionID(), Instant: time.Unix(800, 0)}, Generation: 1}
	group := waterway.SyncGroup{ID: "night-group", Members: []model.DeploymentID{deployment.ID}, Quorum: 1, Program: program.ID, Generation: 1}
	result, err := activator.Activate(context.Background(), group, program, time.Unix(800, 0))
	if err == nil || result.Completed || result.Confirmed != 0 || len(result.Missing) != 1 {
		t.Fatalf("timeout was reported as completed: result=%+v err=%v", result, err)
	}
}
