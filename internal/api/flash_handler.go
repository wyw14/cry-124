package api

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/wyw14/cry-124/internal/backhaul"
	"github.com/wyw14/cry-124/internal/model"
	"github.com/wyw14/cry-124/internal/waterway"
)

type createProgramRequest struct {
	Action    string               `json:"action"`
	ProgramID model.RevisionID     `json:"program_id"`
	GroupID   string               `json:"group_id"`
	Members   []model.DeploymentID `json:"members"`
	Quorum    int                  `json:"quorum"`
	Timeouts  []model.DeploymentID `json:"timeouts"`
	Feedback  []model.LampFeedback `json:"feedback"`
	Name      string               `json:"name"`
	Period    time.Duration        `json:"period"`
	On        time.Duration        `json:"on"`
	Intensity int                  `json:"intensity"`
	RawWeek   uint16               `json:"raw_week"`
	Tow       time.Duration        `json:"tow"`
	Offset    time.Duration        `json:"offset"`
	Locked    *bool                `json:"locked"`
}

func (system *System) listPrograms(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, map[string]any{"flash_programs": system.Programs.List()})
}

func (system *System) createProgram(writer http.ResponseWriter, request *http.Request) {
	var input createProgramRequest
	if err := decodeJSON(request, &input); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	switch input.Action {
	case "activate":
		system.activateProgram(writer, input)
		return
	case "receipt":
		system.recordGroupFeedback(writer, input)
		return
	}
	locked := true
	if input.Locked != nil {
		locked = *input.Locked
	}
	frame := model.GNSSFrame{RawWeek: input.RawWeek, Tow: input.Tow, Offset: input.Offset, Locked: locked, ReceivedAt: time.Now().UTC()}
	snapshot, err := system.Clock.Ingest(frame)
	if err != nil {
		writeError(writer, http.StatusUnprocessableEntity, err)
		return
	}
	if err := system.Clocks.Save(snapshot); err != nil {
		writeError(writer, http.StatusInternalServerError, err)
		return
	}
	system.ClockHistory.Record(frame, snapshot)
	if !locked {
		if last, ok := system.ClockHistory.LastLocked(); ok {
			_, _ = system.Holdover.LoseLock(last, time.Now().UTC())
			_ = system.Holdover.Estimate(time.Now().UTC())
		}
	} else if system.Holdover.State().Active {
		_ = system.Holdover.Restore(snapshot)
	}
	program, err := system.Programs.Stage(input.Name, input.Period, input.On, input.Intensity)
	if err != nil {
		writeError(writer, http.StatusUnprocessableEntity, err)
		return
	}
	program, err = system.Programs.Arm(program.ID, snapshot)
	if err != nil {
		writeError(writer, http.StatusUnprocessableEntity, err)
		return
	}
	if err := system.appendEvent("flash", "program_armed", program, time.Now().UTC()); err != nil {
		writeError(writer, http.StatusInternalServerError, err)
		return
	}
	writeJSON(writer, http.StatusCreated, program)
}

func (system *System) activateProgram(writer http.ResponseWriter, input createProgramRequest) {
	program, ok := system.Programs.Get(input.ProgramID)
	if !ok {
		writeError(writer, http.StatusNotFound, nil)
		return
	}
	snapshot, ok := system.Clocks.Latest()
	if !ok {
		writeError(writer, http.StatusConflict, nil)
		return
	}
	program, err := system.Programs.Arm(program.ID, snapshot)
	if err != nil {
		writeError(writer, http.StatusUnprocessableEntity, err)
		return
	}
	program, err = system.Programs.Activate(input.GroupID, program.ID, time.Now().UTC())
	if err != nil {
		writeError(writer, http.StatusUnprocessableEntity, err)
		return
	}
	for _, deploymentID := range input.Members {
		deployment, found := system.History.Find(deploymentID)
		if found {
			_ = system.Memberships.Join(waterway.Membership{GroupID: input.GroupID, DeploymentID: deploymentID, BeaconID: deployment.BeaconID, Station: "shore-primary"})
		}
	}
	for _, deploymentID := range input.Timeouts {
		system.LampTransport.SetTimeout(deploymentID, true)
	}
	group := waterway.SyncGroup{ID: input.GroupID, Members: append([]model.DeploymentID(nil), input.Members...), Quorum: input.Quorum, Program: program.ID, Generation: program.Generation}
	result, activateErr := system.Activator.Activate(context.Background(), group, program, time.Now().UTC())
	for _, deploymentID := range input.Timeouts {
		system.LampTransport.SetTimeout(deploymentID, false)
	}
	if activateErr != nil {
		writeJSON(writer, http.StatusConflict, map[string]any{"result": result, "error": activateErr.Error()})
		return
	}
	for _, deploymentID := range input.Members {
		binding, ok := system.LampPhases.Get(deploymentID)
		if !ok {
			continue
		}
		command := system.LampPhases.Command(binding, program.Intensity, program.Generation)
		_ = system.LampCommands.Record(deploymentID, command)
		if deployment, found := system.History.Find(deploymentID); found {
			system.Phases.Bind(deployment.BeaconID, program)
		}
	}
	writeJSON(writer, http.StatusAccepted, result)
}

func (system *System) recordGroupFeedback(writer http.ResponseWriter, input createProgramRequest) {
	group := waterway.SyncGroup{ID: input.GroupID, Members: append([]model.DeploymentID(nil), input.Members...), Quorum: input.Quorum, Program: input.ProgramID, Generation: 1}
	if err := system.Groups.Configure(group); err != nil {
		writeError(writer, http.StatusUnprocessableEntity, err)
		return
	}
	confirmed := 0
	completed := false
	for _, feedback := range input.Feedback {
		receipt := backhaul.Receipt{
			TransportID: feedback.TransportID, LinkID: "mirrored", DeploymentID: feedback.DeploymentID,
			DeviceSequence: feedback.DeviceSequence,
			PayloadHash:    model.StableResourceID(string(feedback.DeploymentID), strconv.FormatUint(feedback.DeviceSequence, 10)),
			ReceivedAt:     feedback.ReceivedAt,
		}
		_, _ = system.Receipts.Add(receipt)
		system.LampFeedbacks.Add(feedback)
		confirmed, completed, _ = system.Groups.Record(input.GroupID, feedback)
	}
	missing, _ := system.Groups.Missing(input.GroupID)
	status := waterway.BuildStatus(group, confirmed, missing, time.Now().UTC())
	system.GroupStatus.Update(status)
	writeJSON(writer, http.StatusAccepted, map[string]any{
		"confirmed": confirmed, "completed": completed, "missing": missing,
		"transports": system.Receipts.TransportCount(), "identities": system.Receipts.IdentityCount(),
	})
}
