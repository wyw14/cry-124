package waterway

import (
	"fmt"
	"sort"
	"sync"

	"github.com/wyw14/cry-124/internal/model"
)

type Membership struct {
	GroupID      string             `json:"group_id"`
	DeploymentID model.DeploymentID `json:"deployment_id"`
	BeaconID     model.BeaconID     `json:"beacon_id"`
	Station      string             `json:"station"`
	Active       bool               `json:"active"`
}

type MembershipIndex struct {
	mu      sync.RWMutex
	byGroup map[string]map[model.DeploymentID]Membership
}

func NewMembershipIndex() *MembershipIndex {
	return &MembershipIndex{byGroup: make(map[string]map[model.DeploymentID]Membership)}
}

func (index *MembershipIndex) Join(membership Membership) error {
	if membership.GroupID == "" || membership.DeploymentID == "" || membership.BeaconID == "" {
		return fmt.Errorf("group, deployment and beacon are required")
	}
	index.mu.Lock()
	if index.byGroup[membership.GroupID] == nil {
		index.byGroup[membership.GroupID] = make(map[model.DeploymentID]Membership)
	}
	membership.Active = true
	index.byGroup[membership.GroupID][membership.DeploymentID] = membership
	index.mu.Unlock()
	return nil
}

func (index *MembershipIndex) Active(groupID string) []Membership {
	index.mu.RLock()
	items := make([]Membership, 0)
	for _, membership := range index.byGroup[groupID] {
		if membership.Active {
			items = append(items, membership)
		}
	}
	index.mu.RUnlock()
	sort.Slice(items, func(i, j int) bool { return items[i].DeploymentID < items[j].DeploymentID })
	return items
}

func (index *MembershipIndex) Deployments(groupID string) []model.DeploymentID {
	members := index.Active(groupID)
	result := make([]model.DeploymentID, 0, len(members))
	for _, member := range members {
		result = append(result, member.DeploymentID)
	}
	return result
}
