package model

import "time"

type ControlLease struct {
	ID        LeaseID   `json:"id"`
	BeaconID  BeaconID  `json:"beacon_id"`
	Owner     string    `json:"owner"`
	Token     uint64    `json:"token"`
	GrantedAt time.Time `json:"granted_at"`
	ExpiresAt time.Time `json:"expires_at"`
}

type ControlCommand struct {
	ID           OperationID  `json:"id"`
	BeaconID     BeaconID     `json:"beacon_id"`
	DeploymentID DeploymentID `json:"deployment_id"`
	Owner        string       `json:"owner"`
	FencingToken uint64       `json:"fencing_token"`
	Program      string       `json:"program"`
	Sequence     uint64       `json:"sequence"`
	CreatedAt    time.Time    `json:"created_at"`
}

func (lease ControlLease) Active(at time.Time) bool {
	return lease.Owner != "" && at.Before(lease.ExpiresAt)
}

func (lease ControlLease) Accepts(command ControlCommand, at time.Time) bool {
	return lease.Active(at) && lease.BeaconID == command.BeaconID && lease.Owner == command.Owner && lease.Token == command.FencingToken
}

type TakeoverRequest struct {
	BeaconID BeaconID      `json:"beacon_id"`
	Owner    string        `json:"owner"`
	TTL      time.Duration `json:"ttl"`
	Program  string        `json:"program"`
}

type TakeoverResult struct {
	Lease   ControlLease   `json:"lease"`
	Command ControlCommand `json:"command"`
	Won     bool           `json:"won"`
}
