package api

import "net/http"

func (system *System) listAlerts(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, map[string]any{
		"alerts":   system.Lifecycle.List(),
		"warnings": system.Warnings.Active(),
	})
}
