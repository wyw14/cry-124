package model

import "time"

type PositionObservation struct {
	ID              EventID      `json:"id"`
	BeaconID        BeaconID     `json:"beacon_id"`
	DeploymentID    DeploymentID `json:"deployment_id"`
	DeploymentEpoch uint64       `json:"deployment_epoch"`
	Latitude        float64      `json:"latitude"`
	Longitude       float64      `json:"longitude"`
	AccuracyM       float64      `json:"accuracy_m"`
	CapturedAt      time.Time    `json:"captured_at"`
	ReceivedAt      time.Time    `json:"received_at"`
}

type LampFeedback struct {
	TransportID    string       `json:"transport_id"`
	BeaconID       BeaconID     `json:"beacon_id"`
	DeploymentID   DeploymentID `json:"deployment_id"`
	DeviceSequence uint64       `json:"device_sequence"`
	Intensity      int          `json:"intensity"`
	Confirmed      bool         `json:"confirmed"`
	TimedOut       bool         `json:"timed_out"`
	ReceivedAt     time.Time    `json:"received_at"`
}

type GNSSFrame struct {
	RawWeek    uint16        `json:"raw_week"`
	Tow        time.Duration `json:"tow"`
	Offset     time.Duration `json:"offset"`
	Locked     bool          `json:"locked"`
	ReceivedAt time.Time     `json:"received_at"`
}

type PowerSample struct {
	BeaconID   BeaconID  `json:"beacon_id"`
	Battery    float64   `json:"battery"`
	SolarWatt  float64   `json:"solar_watt"`
	LoadWatt   float64   `json:"load_watt"`
	ObservedAt time.Time `json:"observed_at"`
}

func (observation PositionObservation) SameDeployment(deployment Deployment) bool {
	return observation.DeploymentID == deployment.ID && observation.DeploymentEpoch == deployment.Epoch
}
