package lamp

import (
	"sort"
	"sync"

	"github.com/wyw14/cry-124/internal/model"
)

type FeedbackIndex struct {
	mu          sync.RWMutex
	byTransport map[string]model.LampFeedback
	byMember    map[model.DeploymentID][]string
}

func NewFeedbackIndex() *FeedbackIndex {
	return &FeedbackIndex{byTransport: make(map[string]model.LampFeedback), byMember: make(map[model.DeploymentID][]string)}
}

func (index *FeedbackIndex) Add(feedback model.LampFeedback) bool {
	index.mu.Lock()
	defer index.mu.Unlock()
	if _, exists := index.byTransport[feedback.TransportID]; exists {
		return false
	}
	index.byTransport[feedback.TransportID] = feedback
	index.byMember[feedback.DeploymentID] = append(index.byMember[feedback.DeploymentID], feedback.TransportID)
	return true
}

func (index *FeedbackIndex) Member(deploymentID model.DeploymentID) []model.LampFeedback {
	index.mu.RLock()
	items := make([]model.LampFeedback, 0, len(index.byMember[deploymentID]))
	for _, transportID := range index.byMember[deploymentID] {
		items = append(items, index.byTransport[transportID])
	}
	index.mu.RUnlock()
	sort.SliceStable(items, func(i, j int) bool { return items[i].ReceivedAt.Before(items[j].ReceivedAt) })
	return items
}

func (index *FeedbackIndex) DistinctDeployments() []model.DeploymentID {
	index.mu.RLock()
	items := make([]model.DeploymentID, 0, len(index.byTransport))
	for _, feedback := range index.byTransport {
		items = append(items, feedback.DeploymentID)
	}
	index.mu.RUnlock()
	sort.Slice(items, func(i, j int) bool { return items[i] < items[j] })
	return items
}

func (index *FeedbackIndex) Confirmed(deploymentID model.DeploymentID) bool {
	for _, feedback := range index.Member(deploymentID) {
		if feedback.Confirmed && !feedback.TimedOut {
			return true
		}
	}
	return false
}

func (index *FeedbackIndex) TransportCount() int {
	index.mu.RLock()
	count := len(index.byTransport)
	index.mu.RUnlock()
	return count
}
