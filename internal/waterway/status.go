package waterway

import (
	"sync"
	"time"

	"github.com/wyw14/cry-124/internal/model"
)

type GroupStatus struct {
	GroupID    string               `json:"group_id"`
	ProgramID  model.RevisionID     `json:"program_id"`
	Generation uint64               `json:"generation"`
	Confirmed  int                  `json:"confirmed"`
	Required   int                  `json:"required"`
	Missing    []model.DeploymentID `json:"missing"`
	Completed  bool                 `json:"completed"`
	UpdatedAt  time.Time            `json:"updated_at"`
}

type StatusBook struct {
	mu      sync.RWMutex
	entries map[string]GroupStatus
}

func NewStatusBook() *StatusBook {
	return &StatusBook{entries: make(map[string]GroupStatus)}
}

func (book *StatusBook) Update(status GroupStatus) GroupStatus {
	status.Missing = append([]model.DeploymentID(nil), status.Missing...)
	status.UpdatedAt = status.UpdatedAt.UTC()
	book.mu.Lock()
	current := book.entries[status.GroupID]
	if status.Generation >= current.Generation {
		book.entries[status.GroupID] = status
	} else {
		status = current
	}
	book.mu.Unlock()
	return status
}

func (book *StatusBook) Get(groupID string) (GroupStatus, bool) {
	book.mu.RLock()
	status, ok := book.entries[groupID]
	book.mu.RUnlock()
	status.Missing = append([]model.DeploymentID(nil), status.Missing...)
	return status, ok
}

func BuildStatus(group SyncGroup, confirmed int, missing []model.DeploymentID, at time.Time) GroupStatus {
	return GroupStatus{
		GroupID: group.ID, ProgramID: group.Program, Generation: group.Generation,
		Confirmed: confirmed, Required: group.Quorum, Missing: append([]model.DeploymentID(nil), missing...),
		Completed: confirmed >= group.Quorum, UpdatedAt: at.UTC(),
	}
}
