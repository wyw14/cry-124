package waterway

import (
	"fmt"
	"sort"
	"sync"

	"github.com/wyw14/cry-124/internal/model"
)

type SyncGroup struct {
	ID         string               `json:"id"`
	Members    []model.DeploymentID `json:"members"`
	Quorum     int                  `json:"quorum"`
	Program    model.RevisionID     `json:"program"`
	Generation uint64               `json:"generation"`
}

type ReceiptLedger struct {
	mu       sync.Mutex
	groups   map[string]SyncGroup
	receipts map[string]map[model.DeploymentID][]model.LampFeedback
}

func NewReceiptLedger() *ReceiptLedger {
	return &ReceiptLedger{
		groups:   make(map[string]SyncGroup),
		receipts: make(map[string]map[model.DeploymentID][]model.LampFeedback),
	}
}

func (ledger *ReceiptLedger) Configure(group SyncGroup) error {
	if group.ID == "" || len(group.Members) == 0 {
		return fmt.Errorf("group id and members are required")
	}
	if group.Quorum < 1 || group.Quorum > len(group.Members) {
		return fmt.Errorf("quorum %d is outside group size %d", group.Quorum, len(group.Members))
	}
	group.Members = append([]model.DeploymentID(nil), group.Members...)
	ledger.mu.Lock()
	ledger.groups[group.ID] = group
	ledger.receipts[group.ID] = make(map[model.DeploymentID][]model.LampFeedback)
	ledger.mu.Unlock()
	return nil
}

func (ledger *ReceiptLedger) Record(groupID string, feedback model.LampFeedback) (int, bool, error) {
	ledger.mu.Lock()
	defer ledger.mu.Unlock()
	group, ok := ledger.groups[groupID]
	if !ok {
		return 0, false, fmt.Errorf("group %s not found", groupID)
	}
	if !containsDeployment(group.Members, feedback.DeploymentID) {
		return 0, false, fmt.Errorf("deployment %s is not a group member", feedback.DeploymentID)
	}
	if feedback.Confirmed && !feedback.TimedOut {
		ledger.receipts[groupID][feedback.DeploymentID] = append(ledger.receipts[groupID][feedback.DeploymentID], feedback)
	}
	count := 0
	for _, receipts := range ledger.receipts[groupID] {
		count += len(receipts)
	}
	return count, count >= group.Quorum, nil
}

func (ledger *ReceiptLedger) Missing(groupID string) ([]model.DeploymentID, error) {
	ledger.mu.Lock()
	defer ledger.mu.Unlock()
	group, ok := ledger.groups[groupID]
	if !ok {
		return nil, fmt.Errorf("group %s not found", groupID)
	}
	missing := make([]model.DeploymentID, 0)
	for _, member := range group.Members {
		if len(ledger.receipts[groupID][member]) == 0 {
			missing = append(missing, member)
		}
	}
	sort.Slice(missing, func(i, j int) bool { return missing[i] < missing[j] })
	return missing, nil
}

func containsDeployment(items []model.DeploymentID, target model.DeploymentID) bool {
	for _, item := range items {
		if item == target {
			return true
		}
	}
	return false
}
