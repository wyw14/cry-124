package api

import (
	"net/http"
	"time"
)

type healthResponse struct {
	Status     string         `json:"status"`
	Time       time.Time      `json:"time"`
	Beacons    int            `json:"beacons"`
	Events     int            `json:"events"`
	AISStarted bool           `json:"ais_sender_started"`
	Components int            `json:"components"`
	Inspection map[string]any `json:"inspection"`
}

func (system *System) health(writer http.ResponseWriter, request *http.Request) {
	events, err := systemEventCount(system)
	if err != nil {
		writeError(writer, http.StatusServiceUnavailable, err)
		return
	}
	response := healthResponse{
		Status: "ok", Time: time.Now().UTC(), Beacons: len(system.Deployments.ListBeacons()),
		Events: events, AISStarted: system.Sender.Started(), Components: 15, Inspection: system.inspection(time.Now().UTC()),
	}
	writeJSON(writer, http.StatusOK, response)
}

func systemEventCount(system *System) (int, error) {
	if system.Journal == nil || system.Deployments == nil || system.Programs == nil {
		return 0, http.ErrServerClosed
	}
	return system.Archive.Count() + system.LeaseAudit.Count() + len(system.Programs.List()), nil
}
