package api

import (
	"net/http"
	"time"

	"github.com/wyw14/cry-124/internal/model"
	"github.com/wyw14/cry-124/internal/waterway"
)

type createBeaconRequest struct {
	Action    string         `json:"action"`
	BeaconID  model.BeaconID `json:"beacon_id"`
	Name      string         `json:"name"`
	Waterway  string         `json:"waterway"`
	Device    string         `json:"device"`
	Latitude  float64        `json:"latitude"`
	Longitude float64        `json:"longitude"`
	RadiusM   float64        `json:"radius_m"`
}

type beaconResponse struct {
	Beacon     model.Beacon     `json:"beacon"`
	Deployment model.Deployment `json:"deployment"`
}

func (system *System) listBeacons(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, map[string]any{"beacons": system.Deployments.ListBeacons()})
}

func (system *System) createBeacon(writer http.ResponseWriter, request *http.Request) {
	var input createBeaconRequest
	if err := decodeJSON(request, &input); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	if input.RadiusM <= 0 {
		input.RadiusM = 75
	}
	at := time.Now().UTC()
	anchor := model.Anchor{Latitude: input.Latitude, Longitude: input.Longitude, RadiusM: input.RadiusM, Revision: model.NewRevisionID()}
	if input.Action == "redeploy" {
		deployment, err := system.Deployments.Redeploy(input.BeaconID, input.Device, anchor, at)
		if err != nil {
			writeError(writer, http.StatusUnprocessableEntity, err)
			return
		}
		system.History.Record(deployment)
		system.States.ReplaceDeployment(deployment, at)
		system.LampTransport.Register(deployment)
		if err := system.appendEvent("beacons", "beacon_redeployed", deployment, at); err != nil {
			writeError(writer, http.StatusInternalServerError, err)
			return
		}
		writeJSON(writer, http.StatusAccepted, deployment)
		return
	}
	beaconValue, deployment, err := system.Deployments.Register(input.Name, input.Waterway, input.Device, anchor, at)
	if err != nil {
		writeError(writer, http.StatusUnprocessableEntity, err)
		return
	}
	system.States.Initialize(deployment, at)
	system.History.Record(deployment)
	system.LampTransport.Register(deployment)
	segment := system.Segments.List()
	if len(segment) == 0 {
		_ = system.Segments.Put(waterway.Segment{ID: model.StableResourceID("segment", input.Waterway), Name: input.Waterway, Station: "shore-primary", Beacons: []model.BeaconID{beaconValue.ID}, Priority: 1})
	} else {
		_ = system.Segments.Assign(segment[0].ID, beaconValue.ID)
	}
	if err := system.appendEvent("beacons", "beacon_registered", beaconResponse{Beacon: beaconValue, Deployment: deployment}, at); err != nil {
		writeError(writer, http.StatusInternalServerError, err)
		return
	}
	writeJSON(writer, http.StatusCreated, beaconResponse{Beacon: beaconValue, Deployment: deployment})
}
