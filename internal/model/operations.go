package model

import "time"

type PowerMode string

const (
	PowerNormal     PowerMode = "normal"
	PowerConserving PowerMode = "conserving"
	PowerCritical   PowerMode = "critical"
	PowerDark       PowerMode = "dark"
	PowerRecovering PowerMode = "recovering"
)

type PowerPlan struct {
	Revision      RevisionID    `json:"revision"`
	BeaconID      BeaconID      `json:"beacon_id"`
	Mode          PowerMode     `json:"mode"`
	LampIntensity int           `json:"lamp_intensity"`
	AISInterval   time.Duration `json:"ais_interval"`
	StableSamples int           `json:"stable_samples"`
	UpdatedAt     time.Time     `json:"updated_at"`
}

type BroadcastSession struct {
	Generation   RevisionID    `json:"generation"`
	OperationID  OperationID   `json:"operation_id"`
	BeaconID     BeaconID      `json:"beacon_id"`
	DeploymentID DeploymentID  `json:"deployment_id"`
	MMSI         string        `json:"mmsi"`
	Mode         string        `json:"mode"`
	Clock        ClockSnapshot `json:"clock"`
	StartedAt    time.Time     `json:"started_at"`
	Active       bool          `json:"active"`
}

type AISMessage struct {
	Session    RevisionID    `json:"session"`
	MMSI       string        `json:"mmsi"`
	Mode       string        `json:"mode"`
	Deployment DeploymentID  `json:"deployment"`
	SentAt     time.Time     `json:"sent_at"`
	Clock      ClockSnapshot `json:"clock"`
}

type AlertState string

const (
	AlertSuspected AlertState = "suspected"
	AlertConfirmed AlertState = "confirmed"
	AlertWarning   AlertState = "warning_active"
	AlertRecovered AlertState = "recovered"
	AlertClosed    AlertState = "closed"
)

type Alert struct {
	ID           EventID      `json:"id"`
	BeaconID     BeaconID     `json:"beacon_id"`
	DeploymentID DeploymentID `json:"deployment_id"`
	Kind         string       `json:"kind"`
	State        AlertState   `json:"state"`
	Detail       string       `json:"detail"`
	Generation   uint64       `json:"generation"`
	UpdatedAt    time.Time    `json:"updated_at"`
}
