package position

import (
	"sort"
	"sync"
	"time"

	"github.com/wyw14/cry-124/internal/model"
)

type Archive struct {
	mu      sync.RWMutex
	byID    map[model.EventID]model.PositionObservation
	byEpoch map[model.DeploymentID][]model.EventID
}

func NewArchive() *Archive {
	return &Archive{byID: make(map[model.EventID]model.PositionObservation), byEpoch: make(map[model.DeploymentID][]model.EventID)}
}

func (archive *Archive) Store(observation model.PositionObservation) bool {
	archive.mu.Lock()
	defer archive.mu.Unlock()
	if _, exists := archive.byID[observation.ID]; exists {
		return false
	}
	archive.byID[observation.ID] = observation
	archive.byEpoch[observation.DeploymentID] = append(archive.byEpoch[observation.DeploymentID], observation.ID)
	return true
}

func (archive *Archive) ForDeployment(deploymentID model.DeploymentID) []model.PositionObservation {
	archive.mu.RLock()
	items := make([]model.PositionObservation, 0, len(archive.byEpoch[deploymentID]))
	for _, id := range archive.byEpoch[deploymentID] {
		items = append(items, archive.byID[id])
	}
	archive.mu.RUnlock()
	sort.Slice(items, func(i, j int) bool { return items[i].CapturedAt.Before(items[j].CapturedAt) })
	return items
}

func (archive *Archive) Between(deploymentID model.DeploymentID, start, end time.Time) []model.PositionObservation {
	items := archive.ForDeployment(deploymentID)
	result := make([]model.PositionObservation, 0)
	for _, item := range items {
		if !item.CapturedAt.Before(start) && item.CapturedAt.Before(end) {
			result = append(result, item)
		}
	}
	return result
}

func (archive *Archive) Count() int {
	archive.mu.RLock()
	count := len(archive.byID)
	archive.mu.RUnlock()
	return count
}

func (archive *Archive) Latest(deploymentID model.DeploymentID) (model.PositionObservation, bool) {
	items := archive.ForDeployment(deploymentID)
	if len(items) == 0 {
		return model.PositionObservation{}, false
	}
	return items[len(items)-1], true
}
