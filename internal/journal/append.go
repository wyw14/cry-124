package journal

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/wyw14/cry-124/internal/model"
)

type Journal struct {
	mu        sync.Mutex
	path      string
	sequences map[string]uint64
}

func New(path string) (*Journal, error) {
	if path == "" {
		return nil, fmt.Errorf("journal path is required")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, fmt.Errorf("create journal directory: %w", err)
	}
	journal := &Journal{path: path, sequences: make(map[string]uint64)}
	if err := journal.rebuildSequences(); err != nil {
		return nil, err
	}
	return journal, nil
}

func (journal *Journal) Append(event model.Event) (model.Event, error) {
	journal.mu.Lock()
	defer journal.mu.Unlock()
	if event.Stream == "" || event.Kind == "" {
		return model.Event{}, fmt.Errorf("event stream and kind are required")
	}
	journal.sequences[event.Stream]++
	event.Sequence = journal.sequences[event.Stream]
	if event.ID == "" {
		event.ID = model.NewEventID()
	}
	if event.OccurredAt.IsZero() {
		event.OccurredAt = time.Now().UTC()
	}
	payload, err := json.Marshal(event)
	if err != nil {
		return model.Event{}, fmt.Errorf("marshal journal event: %w", err)
	}
	file, err := os.OpenFile(journal.path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return model.Event{}, fmt.Errorf("open journal: %w", err)
	}
	if _, err := file.Write(append(payload, '\n')); err != nil {
		file.Close()
		return model.Event{}, fmt.Errorf("append journal: %w", err)
	}
	if err := file.Sync(); err != nil {
		file.Close()
		return model.Event{}, fmt.Errorf("sync journal: %w", err)
	}
	if err := file.Close(); err != nil {
		return model.Event{}, fmt.Errorf("close journal: %w", err)
	}
	return event, nil
}

func (journal *Journal) rebuildSequences() error {
	events, err := ReadEvents(journal.path)
	if err != nil {
		return err
	}
	for _, event := range events {
		if event.Sequence > journal.sequences[event.Stream] {
			journal.sequences[event.Stream] = event.Sequence
		}
	}
	return nil
}

func ReadEvents(path string) ([]model.Event, error) {
	file, err := os.Open(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("open journal for read: %w", err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	events := make([]model.Event, 0)
	for scanner.Scan() {
		var event model.Event
		if err := json.Unmarshal(scanner.Bytes(), &event); err != nil {
			return nil, fmt.Errorf("decode journal line: %w", err)
		}
		events = append(events, event)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scan journal: %w", err)
	}
	return events, nil
}
