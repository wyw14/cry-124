package journal

import (
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/wyw14/cry-124/internal/model"
)

type OperationStore struct {
	mu         sync.RWMutex
	journal    *Journal
	operations map[model.OperationID]model.OperationRecord
}

func NewOperationStore(journal *Journal) *OperationStore {
	return &OperationStore{journal: journal, operations: make(map[model.OperationID]model.OperationRecord)}
}

func (store *OperationStore) Begin(id model.OperationID, kind string, at time.Time) (model.OperationRecord, bool, error) {
	if id == "" || kind == "" {
		return model.OperationRecord{}, false, fmt.Errorf("operation id and kind are required")
	}
	store.mu.Lock()
	defer store.mu.Unlock()
	if existing, ok := store.operations[id]; ok {
		return existing, true, nil
	}
	record := model.OperationRecord{ID: id, Kind: kind, State: "started", UpdatedAt: at.UTC()}
	event, err := model.NewEvent("operations", "operation_started", record, at)
	if err != nil {
		return model.OperationRecord{}, false, err
	}
	event.OperationID = id
	if _, err := store.journal.Append(event); err != nil {
		return model.OperationRecord{}, false, err
	}
	store.operations[id] = record
	return record, false, nil
}

func (store *OperationStore) Complete(id model.OperationID, value any, at time.Time) (model.OperationRecord, error) {
	payload, err := json.Marshal(value)
	if err != nil {
		return model.OperationRecord{}, fmt.Errorf("marshal operation result: %w", err)
	}
	store.mu.Lock()
	defer store.mu.Unlock()
	record, ok := store.operations[id]
	if !ok {
		return model.OperationRecord{}, fmt.Errorf("operation %s has not started", id)
	}
	if record.State == "completed" {
		return record, nil
	}
	record.State = "completed"
	record.Result = payload
	record.UpdatedAt = at.UTC()
	event, err := model.NewEvent("operations", "operation_completed", record, at)
	if err != nil {
		return model.OperationRecord{}, err
	}
	event.OperationID = id
	if _, err := store.journal.Append(event); err != nil {
		return model.OperationRecord{}, err
	}
	store.operations[id] = record
	return record, nil
}

func (store *OperationStore) Get(id model.OperationID) (model.OperationRecord, bool) {
	store.mu.RLock()
	record, ok := store.operations[id]
	store.mu.RUnlock()
	record.Result = append([]byte(nil), record.Result...)
	return record, ok
}
