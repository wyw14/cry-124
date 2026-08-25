package api

import (
	"net/http"
	"time"

	"github.com/wyw14/cry-124/internal/model"
	"github.com/wyw14/cry-124/internal/power"
)

type powerRequest struct {
	BeaconID  model.BeaconID `json:"beacon_id"`
	Battery   float64        `json:"battery"`
	SolarWatt float64        `json:"solar_watt"`
	LoadWatt  float64        `json:"load_watt"`
}

func (system *System) listPower(writer http.ResponseWriter, request *http.Request) {
	beaconID := model.BeaconID(request.URL.Query().Get("beacon_id"))
	if beaconID == "" {
		writeJSON(writer, http.StatusOK, map[string]any{"plans": []model.PowerPlan{}})
		return
	}
	plan, ok := system.Power.Current(beaconID)
	if !ok {
		writeJSON(writer, http.StatusOK, map[string]any{"plans": []model.PowerPlan{}})
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"plans": []model.PowerPlan{plan}})
}

func (system *System) recordPower(writer http.ResponseWriter, request *http.Request) {
	var input powerRequest
	if err := decodeJSON(request, &input); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	at := time.Now().UTC()
	sample := model.PowerSample{BeaconID: input.BeaconID, Battery: input.Battery, SolarWatt: input.SolarWatt, LoadWatt: input.LoadWatt, ObservedAt: at}
	plan := system.Power.Evaluate(sample)
	budget, err := power.Allocate(input.SolarWatt+input.Battery*100, []power.LoadRequest{
		{Name: "lamp", Requested: float64(plan.LampIntensity), Minimum: 20, Priority: 1},
		{Name: "ais", Requested: 15, Minimum: 5, Priority: 2},
	}, at)
	if err != nil {
		writeError(writer, http.StatusUnprocessableEntity, err)
		return
	}
	system.Budgets.Save(input.BeaconID, budget)
	if err := system.PowerCoordinator.Apply(plan); err != nil {
		writeError(writer, http.StatusInternalServerError, err)
		return
	}
	if plan.Mode == model.PowerCritical || plan.Mode == model.PowerDark {
		_ = system.Outages.PowerPlan(plan)
	} else if plan.Mode == model.PowerNormal {
		_, _, _ = system.Outages.Recover(plan.BeaconID, at)
	}
	if err := system.appendEvent("power", "power_plan_applied", plan, at); err != nil {
		writeError(writer, http.StatusInternalServerError, err)
		return
	}
	if _, err := system.Snapshots.Save("power", system.Power.Snapshot(), at); err != nil {
		writeError(writer, http.StatusInternalServerError, err)
		return
	}
	writeJSON(writer, http.StatusAccepted, map[string]any{"plan": plan, "budget": budget})
}
