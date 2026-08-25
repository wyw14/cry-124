package model

import (
	"encoding/json"
	"fmt"
	"time"
)

type Event struct {
	ID           EventID         `json:"id"`
	Stream       string          `json:"stream"`
	Sequence     uint64          `json:"sequence"`
	Kind         string          `json:"kind"`
	OccurredAt   time.Time       `json:"occurred_at"`
	OperationID  OperationID     `json:"operation_id,omitempty"`
	DeploymentID DeploymentID    `json:"deployment_id,omitempty"`
	Payload      json.RawMessage `json:"payload"`
}

func NewEvent(stream, kind string, value any, at time.Time) (Event, error) {
	payload, err := json.Marshal(value)
	if err != nil {
		return Event{}, fmt.Errorf("marshal event payload: %w", err)
	}
	return Event{
		ID:         NewEventID(),
		Stream:     stream,
		Kind:       kind,
		OccurredAt: at.UTC(),
		Payload:    payload,
	}, nil
}

type OperationRecord struct {
	ID        OperationID     `json:"id"`
	Kind      string          `json:"kind"`
	State     string          `json:"state"`
	Result    json.RawMessage `json:"result"`
	UpdatedAt time.Time       `json:"updated_at"`
}
