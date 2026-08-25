package api

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/wyw14/cry-124/internal/journal"
	"github.com/wyw14/cry-124/internal/model"
)

type aisRequest struct {
	Action      string                                    `json:"action"`
	Aliases     map[model.DeploymentID]model.DeploymentID `json:"aliases"`
	Sessions    []model.BroadcastSession                  `json:"sessions"`
	OperationID string                                    `json:"operation_id"`
	BeaconID    model.BeaconID                            `json:"beacon_id"`
	MMSI        string                                    `json:"mmsi"`
	Mode        string                                    `json:"mode"`
}

func (system *System) listAISSessions(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, map[string]any{"sessions": system.Sessions.List()})
}

func (system *System) startAISSession(writer http.ResponseWriter, request *http.Request) {
	var input aisRequest
	if err := decodeJSON(request, &input); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	if input.Action == "recover" {
		result, err := system.Recovery.Recover(journal.RecoveryInput{Aliases: input.Aliases, Sessions: input.Sessions})
		if err != nil {
			writeError(writer, http.StatusConflict, err)
			return
		}
		writeJSON(writer, http.StatusAccepted, result)
		return
	}
	if input.Action == "stop" {
		writeJSON(writer, http.StatusAccepted, map[string]any{"stopped": system.Sessions.Stop(input.BeaconID)})
		return
	}
	operationID, err := model.ParseOperationID(input.OperationID)
	if err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	deployment, ok := system.Deployments.Current(input.BeaconID)
	if !ok {
		writeError(writer, http.StatusNotFound, nil)
		return
	}
	snapshot, ok := system.Clocks.Latest()
	if !ok {
		frame := model.GNSSFrame{RawWeek: 252, Tow: 3 * 24 * time.Hour, Locked: true, ReceivedAt: time.Now().UTC()}
		snapshot, err = system.Clock.Ingest(frame)
		if err != nil {
			writeError(writer, http.StatusInternalServerError, err)
			return
		}
		_ = system.Clocks.Save(snapshot)
		system.ClockHistory.Record(frame, snapshot)
	}
	_, repeated, err := system.Operations.Begin(operationID, "ais_mode", time.Now().UTC())
	if err != nil {
		writeError(writer, http.StatusInternalServerError, err)
		return
	}
	session, resumed, err := system.Sessions.Start(operationID, deployment, input.MMSI, input.Mode, snapshot, time.Now().UTC())
	if err != nil {
		writeError(writer, http.StatusUnprocessableEntity, err)
		return
	}
	message, sequence, err := system.Encoder.Encode(session)
	if err != nil {
		writeError(writer, http.StatusInternalServerError, err)
		return
	}
	if payload, marshalErr := json.Marshal(message); marshalErr == nil {
		_, _ = system.Sender.Send(context.Background(), session.BeaconID, session.DeploymentID, "ais_aton", payload, time.Now().UTC())
	}
	if _, err := system.Operations.Complete(operationID, session, time.Now().UTC()); err != nil {
		writeError(writer, http.StatusInternalServerError, err)
		return
	}
	writeJSON(writer, http.StatusAccepted, map[string]any{"session": session, "message": message, "sequence": sequence, "resumed": resumed || repeated})
}
