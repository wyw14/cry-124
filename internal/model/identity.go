package model

import (
	"fmt"
	"strings"

	"github.com/google/uuid"
)

type BeaconID string
type DeploymentID string
type OperationID string
type RevisionID string
type LeaseID string
type EventID string

func NewBeaconID() BeaconID {
	return BeaconID(uuid.NewString())
}

func NewDeploymentID() DeploymentID {
	return DeploymentID(uuid.NewString())
}

func NewOperationID() OperationID {
	return OperationID(uuid.NewString())
}

func NewRevisionID() RevisionID {
	return RevisionID(uuid.NewString())
}

func NewLeaseID() LeaseID {
	return LeaseID(uuid.NewString())
}

func NewEventID() EventID {
	return EventID(uuid.NewString())
}

func ParseOperationID(value string) (OperationID, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", fmt.Errorf("operation id is required")
	}
	if _, err := uuid.Parse(value); err != nil {
		return "", fmt.Errorf("invalid operation id: %w", err)
	}
	return OperationID(value), nil
}

func StableResourceID(parts ...string) string {
	joined := strings.Join(parts, ":")
	return uuid.NewSHA1(uuid.NameSpaceURL, []byte(joined)).String()
}
