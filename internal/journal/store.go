package journal

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type Snapshot struct {
	Revision  string          `json:"revision"`
	CreatedAt time.Time       `json:"created_at"`
	Payload   json.RawMessage `json:"payload"`
}

type SnapshotStore struct {
	mu  sync.Mutex
	dir string
}

func NewSnapshotStore(dir string) *SnapshotStore {
	return &SnapshotStore{dir: dir}
}

func (store *SnapshotStore) Save(name string, value any, at time.Time) (Snapshot, error) {
	payload, err := json.Marshal(value)
	if err != nil {
		return Snapshot{}, fmt.Errorf("marshal snapshot: %w", err)
	}
	snapshot := Snapshot{Revision: fmt.Sprintf("%s-%d", name, at.UTC().UnixNano()), CreatedAt: at.UTC(), Payload: payload}
	encoded, err := json.MarshalIndent(snapshot, "", "  ")
	if err != nil {
		return Snapshot{}, fmt.Errorf("encode snapshot envelope: %w", err)
	}
	store.mu.Lock()
	defer store.mu.Unlock()
	if err := os.MkdirAll(store.dir, 0o755); err != nil {
		return Snapshot{}, fmt.Errorf("create snapshot directory: %w", err)
	}
	path := filepath.Join(store.dir, name+".json")
	temporary := path + ".tmp"
	if err := os.WriteFile(temporary, append(encoded, '\n'), 0o600); err != nil {
		return Snapshot{}, fmt.Errorf("write snapshot temporary file: %w", err)
	}
	if err := os.Rename(temporary, path); err != nil {
		return Snapshot{}, fmt.Errorf("replace snapshot: %w", err)
	}
	return snapshot, nil
}

func (store *SnapshotStore) Load(name string, target any) (Snapshot, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	payload, err := os.ReadFile(filepath.Join(store.dir, name+".json"))
	if err != nil {
		return Snapshot{}, fmt.Errorf("read snapshot: %w", err)
	}
	var snapshot Snapshot
	if err := json.Unmarshal(payload, &snapshot); err != nil {
		return Snapshot{}, fmt.Errorf("decode snapshot: %w", err)
	}
	if err := json.Unmarshal(snapshot.Payload, target); err != nil {
		return Snapshot{}, fmt.Errorf("decode snapshot payload: %w", err)
	}
	return snapshot, nil
}

func (store *SnapshotStore) Exists(name string) bool {
	store.mu.Lock()
	_, err := os.Stat(filepath.Join(store.dir, name+".json"))
	store.mu.Unlock()
	return err == nil
}
