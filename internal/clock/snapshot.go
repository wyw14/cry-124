package clock

import (
	"fmt"
	"sync"
	"time"

	"github.com/wyw14/cry-124/internal/model"
)

type SnapshotStore struct {
	mu      sync.RWMutex
	latest  model.ClockSnapshot
	byID    map[model.RevisionID]model.ClockSnapshot
	ordered []model.RevisionID
}

func NewSnapshotStore() *SnapshotStore {
	return &SnapshotStore{byID: make(map[model.RevisionID]model.ClockSnapshot)}
}

func (store *SnapshotStore) Save(snapshot model.ClockSnapshot) error {
	if snapshot.Revision == "" || snapshot.Instant.IsZero() {
		return fmt.Errorf("snapshot revision and instant are required")
	}
	store.mu.Lock()
	if _, exists := store.byID[snapshot.Revision]; !exists {
		store.ordered = append(store.ordered, snapshot.Revision)
	}
	store.byID[snapshot.Revision] = snapshot
	if store.latest.Instant.IsZero() || !snapshot.Instant.Before(store.latest.Instant) {
		store.latest = snapshot
	}
	store.mu.Unlock()
	return nil
}

func (store *SnapshotStore) Latest() (model.ClockSnapshot, bool) {
	store.mu.RLock()
	snapshot := store.latest
	store.mu.RUnlock()
	return snapshot, !snapshot.Instant.IsZero()
}

func (store *SnapshotStore) Get(revision model.RevisionID) (model.ClockSnapshot, bool) {
	store.mu.RLock()
	snapshot, ok := store.byID[revision]
	store.mu.RUnlock()
	return snapshot, ok
}

func (store *SnapshotStore) AtOrBefore(at time.Time) (model.ClockSnapshot, bool) {
	store.mu.RLock()
	defer store.mu.RUnlock()
	var selected model.ClockSnapshot
	for _, revision := range store.ordered {
		candidate := store.byID[revision]
		if candidate.Instant.After(at) {
			continue
		}
		if selected.Instant.IsZero() || candidate.Instant.After(selected.Instant) {
			selected = candidate
		}
	}
	return selected, !selected.Instant.IsZero()
}

func (store *SnapshotStore) Revisions() []model.RevisionID {
	store.mu.RLock()
	items := append([]model.RevisionID(nil), store.ordered...)
	store.mu.RUnlock()
	return items
}
