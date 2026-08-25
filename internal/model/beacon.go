package model

import "time"

type DeploymentState string

const (
	DeploymentPrepared       DeploymentState = "prepared"
	DeploymentCommissioned   DeploymentState = "commissioned"
	DeploymentActive         DeploymentState = "active"
	DeploymentRecovered      DeploymentState = "recovered"
	DeploymentDecommissioned DeploymentState = "decommissioned"
)

type Anchor struct {
	Latitude  float64    `json:"latitude"`
	Longitude float64    `json:"longitude"`
	RadiusM   float64    `json:"radius_m"`
	Revision  RevisionID `json:"revision"`
}

type Deployment struct {
	ID             DeploymentID    `json:"id"`
	BeaconID       BeaconID        `json:"beacon_id"`
	Epoch          uint64          `json:"epoch"`
	State          DeploymentState `json:"state"`
	DeviceIdentity string          `json:"device_identity"`
	Anchor         Anchor          `json:"anchor"`
	ActivatedAt    time.Time       `json:"activated_at"`
}

type Beacon struct {
	ID                BeaconID     `json:"id"`
	Name              string       `json:"name"`
	Waterway          string       `json:"waterway"`
	CurrentDeployment DeploymentID `json:"current_deployment"`
	Mode              string       `json:"mode"`
	UpdatedAt         time.Time    `json:"updated_at"`
}

func (deployment Deployment) IsCurrent(epoch uint64) bool {
	return deployment.State == DeploymentActive && deployment.Epoch == epoch
}

func (deployment Deployment) WithState(state DeploymentState, at time.Time) Deployment {
	deployment.State = state
	if state == DeploymentActive {
		deployment.ActivatedAt = at.UTC()
	}
	return deployment
}
