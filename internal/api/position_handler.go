package api

import (
	"net/http"
	"time"

	"github.com/wyw14/cry-124/internal/model"
)

type positionRequest struct {
	BeaconID        model.BeaconID     `json:"beacon_id"`
	DeploymentID    model.DeploymentID `json:"deployment_id"`
	DeploymentEpoch uint64             `json:"deployment_epoch"`
	Latitude        float64            `json:"latitude"`
	Longitude       float64            `json:"longitude"`
	AccuracyM       float64            `json:"accuracy_m"`
	CapturedAt      time.Time          `json:"captured_at"`
}

func (system *System) listPositions(writer http.ResponseWriter, request *http.Request) {
	beaconID := model.BeaconID(request.URL.Query().Get("beacon_id"))
	if beaconID == "" {
		writeJSON(writer, http.StatusOK, map[string]any{"positions": []model.PositionObservation{}})
		return
	}
	deployment, ok := system.Deployments.Current(beaconID)
	if !ok {
		writeError(writer, http.StatusNotFound, nil)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"positions": system.Archive.ForDeployment(deployment.ID)})
}

func (system *System) ingestPosition(writer http.ResponseWriter, request *http.Request) {
	var input positionRequest
	if err := decodeJSON(request, &input); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	if input.CapturedAt.IsZero() {
		input.CapturedAt = time.Now().UTC()
	}
	observation := model.PositionObservation{
		ID: model.NewEventID(), BeaconID: input.BeaconID, DeploymentID: input.DeploymentID,
		DeploymentEpoch: input.DeploymentEpoch, Latitude: input.Latitude, Longitude: input.Longitude,
		AccuracyM: input.AccuracyM, CapturedAt: input.CapturedAt.UTC(),
	}
	quality := system.Quality.Evaluate(observation, time.Now().UTC())
	if !quality.Accepted {
		writeJSON(writer, http.StatusUnprocessableEntity, quality)
		return
	}
	result, err := system.Positions.Ingest(observation, time.Now().UTC())
	if err != nil {
		writeError(writer, http.StatusUnprocessableEntity, err)
		return
	}
	system.Archive.Store(result.Observation)
	alertValue, _, alertErr := system.Drift.Apply(result, time.Now().UTC())
	if alertErr != nil {
		writeError(writer, http.StatusInternalServerError, alertErr)
		return
	}
	if err := system.appendEvent("positions", "position_received", result, time.Now().UTC()); err != nil {
		writeError(writer, http.StatusInternalServerError, err)
		return
	}
	writeJSON(writer, http.StatusAccepted, map[string]any{"result": result, "alert": alertValue})
}
