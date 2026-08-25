package api

import (
	"net/http"
	"time"

	"github.com/wyw14/cry-124/internal/backhaul"
	"github.com/wyw14/cry-124/internal/lease"
	"github.com/wyw14/cry-124/internal/model"
)

type controlRequest struct {
	Action    string         `json:"action"`
	LinkID    string         `json:"link_id"`
	QueueOnly bool           `json:"queue_only"`
	BeaconID  model.BeaconID `json:"beacon_id"`
	Owner     string         `json:"owner"`
	TTL       time.Duration  `json:"ttl"`
	Program   string         `json:"program"`
}

func (system *System) listControlLeases(writer http.ResponseWriter, request *http.Request) {
	beaconID := model.BeaconID(request.URL.Query().Get("beacon_id"))
	if beaconID == "" {
		writeJSON(writer, http.StatusOK, map[string]any{"leases": []model.ControlLease{}})
		return
	}
	leaseValue, ok := system.Leases.Current(beaconID, time.Now().UTC())
	if !ok {
		writeJSON(writer, http.StatusOK, map[string]any{"leases": []model.ControlLease{}})
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"leases": []model.ControlLease{leaseValue}})
}

func (system *System) takeControl(writer http.ResponseWriter, request *http.Request) {
	var input controlRequest
	if err := decodeJSON(request, &input); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	if input.TTL <= 0 {
		input.TTL = time.Minute
	}
	if input.Action == "replay" {
		items, err := system.Replayer.Replay(input.LinkID, time.Now().UTC())
		if err != nil {
			writeError(writer, http.StatusConflict, err)
			return
		}
		writeJSON(writer, http.StatusAccepted, map[string]any{"commands": items, "archived": system.Replayer.Archived(), "pending": system.Replayer.Pending(input.LinkID)})
		return
	}
	if _, ok := system.Links.Active(input.BeaconID); !ok {
		_ = system.Links.Report(backhaul.LinkState{ID: "shore-primary", Station: input.Owner, BeaconID: input.BeaconID, Online: true, Priority: 1, UpdatedAt: time.Now().UTC()})
	}
	requestValue := model.TakeoverRequest{BeaconID: input.BeaconID, Owner: input.Owner, TTL: input.TTL, Program: input.Program}
	leaseValue, link, err := system.Links.Takeover(requestValue, time.Now().UTC())
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	deployment, ok := system.Deployments.Current(input.BeaconID)
	if !ok {
		writeError(writer, http.StatusNotFound, nil)
		return
	}
	operationID := model.NewOperationID()
	command, err := system.Commands.Build(leaseValue, deployment, input.Program, operationID, time.Now().UTC())
	if err != nil {
		writeError(writer, http.StatusUnprocessableEntity, err)
		return
	}
	if input.QueueOnly {
		linkID := input.LinkID
		if linkID == "" {
			linkID = link.ID
		}
		if err := system.Replayer.Enqueue(linkID, command, time.Now().UTC()); err != nil {
			writeError(writer, http.StatusUnprocessableEntity, err)
			return
		}
		writeJSON(writer, http.StatusAccepted, map[string]any{"lease": leaseValue, "command": command, "queued": true, "link": link})
		return
	}
	state, err := system.Commands.Execute(command, time.Now().UTC())
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	system.LeaseAudit.Append(lease.AuditRecord{BeaconID: input.BeaconID, Owner: input.Owner, Token: leaseValue.Token, Action: "acquired", At: time.Now().UTC()})
	result := model.TakeoverResult{Lease: leaseValue, Command: command, Won: true}
	if err := system.appendEvent("control", "control_acquired", result, time.Now().UTC()); err != nil {
		writeError(writer, http.StatusInternalServerError, err)
		return
	}
	writeJSON(writer, http.StatusAccepted, map[string]any{"result": result, "link": link, "state": state})
}
