package journal

import (
	"testing"
	"time"

	"github.com/wyw14/cry-124/internal/aisaton"
	"github.com/wyw14/cry-124/internal/backhaul"
	"github.com/wyw14/cry-124/internal/beacon"
	"github.com/wyw14/cry-124/internal/lease"
	"github.com/wyw14/cry-124/internal/model"
)

func TestRecoveryAppliesDeploymentAliasesBeforeAISSenders(t *testing.T) {
	oldID := model.DeploymentID("deployment-old")
	currentID := model.DeploymentID("deployment-current")
	aliases := beacon.NewAliasBook()
	queue := aisaton.NewRecoveryQueue()
	links := backhaul.NewFailoverManager(lease.NewControlManager())
	sender := backhaul.NewSender(links)
	coordinator := NewRecoveryCoordinator(aliases, queue, sender)
	session := model.BroadcastSession{Generation: model.NewRevisionID(), OperationID: model.NewOperationID(), BeaconID: "beacon-recovery", DeploymentID: oldID, MMSI: "123456789", Mode: "physical", StartedAt: time.Unix(900, 0), Active: true}
	result, err := coordinator.Recover(RecoveryInput{Aliases: map[model.DeploymentID]model.DeploymentID{oldID: currentID}, Sessions: []model.BroadcastSession{session}})
	if err != nil {
		t.Fatal(err)
	}
	if !result.SenderStarted || len(result.SessionsStarted) != 1 || result.SessionsStarted[0].Session.DeploymentID != currentID {
		t.Fatalf("AIS sender started with unresolved deployment: %+v", result)
	}
}
