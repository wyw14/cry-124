package waterway

import (
	"testing"
	"time"

	"github.com/wyw14/cry-124/internal/lamp"
	"github.com/wyw14/cry-124/internal/model"
)

func TestSyncQuorumCountsDistinctBeaconDeployments(t *testing.T) {
	members := []model.DeploymentID{"deployment-a", "deployment-b", "deployment-c"}
	ledger := NewReceiptLedger()
	if err := ledger.Configure(SyncGroup{ID: "group-one", Members: members, Quorum: 3}); err != nil {
		t.Fatal(err)
	}
	index := lamp.NewFeedbackIndex()
	feedbacks := []model.LampFeedback{
		{TransportID: "sat-a", DeploymentID: members[0], DeviceSequence: 7, Confirmed: true, ReceivedAt: time.Unix(700, 0)},
		{TransportID: "vhf-a", DeploymentID: members[0], DeviceSequence: 7, Confirmed: true, ReceivedAt: time.Unix(701, 0)},
		{TransportID: "sat-b", DeploymentID: members[1], DeviceSequence: 4, Confirmed: true, ReceivedAt: time.Unix(702, 0)},
	}
	count := 0
	completed := false
	for _, feedback := range feedbacks {
		index.Add(feedback)
		count, completed, _ = ledger.Record("group-one", feedback)
	}
	if count != 2 || completed {
		t.Fatalf("mirrored receipt counted as member: count=%d completed=%v", count, completed)
	}
	if distinct := index.DistinctDeployments(); len(distinct) != 2 {
		t.Fatalf("feedback index exposed %d deployments for two members: %v", len(distinct), distinct)
	}
}
