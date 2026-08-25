package api

import (
	"time"

	"github.com/wyw14/cry-124/internal/aisaton"
	"github.com/wyw14/cry-124/internal/backhaul"
	"github.com/wyw14/cry-124/internal/beacon"
	"github.com/wyw14/cry-124/internal/lamp"
	"github.com/wyw14/cry-124/internal/model"
	"github.com/wyw14/cry-124/internal/position"
)

func (system *System) inspection(at time.Time) map[string]any {
	beacons := system.Deployments.ListBeacons()
	deployments := system.History.All()
	states := make([]beacon.RuntimeState, 0, len(beacons))
	positionCount := 0
	trackLength := 0.0
	for _, beaconValue := range beacons {
		state, _ := system.States.Get(beaconValue.ID)
		states = append(states, state)
		current, ok := system.Deployments.Current(beaconValue.ID)
		if !ok {
			continue
		}
		_ = current.IsCurrent(current.Epoch)
		_ = current.WithState(current.State, at)
		observations := system.Positions.History(current.ID)
		positionCount += len(observations)
		points := make([][2]float64, 0, len(observations))
		for _, observation := range observations {
			points = append(points, [2]float64{observation.Latitude, observation.Longitude})
			_ = inspectBoundary(current.Anchor, observation.Latitude, observation.Longitude)
			_ = position.AccuracyAdjustedDistance(position.DistanceMeters(observation.Latitude, observation.Longitude, current.Anchor.Latitude, current.Anchor.Longitude), observation.AccuracyM)
		}
		trackLength += position.TrackLength(points)
		_, _ = system.Positions.Latest(beaconValue.ID)
		_, _ = system.Archive.Latest(current.ID)
		_ = system.Archive.Between(current.ID, at.Add(-24*time.Hour), at)
		_ = system.History.ForBeacon(beaconValue.ID)
		_, _ = system.Power.Current(beaconValue.ID)
		_, _ = system.Budgets.Get(beaconValue.ID)
		_ = system.PowerCoordinator.Applied(beaconValue.ID)
		_ = system.FlashDegrader.Intensity(beaconValue.ID)
		_ = system.FlashDegrader.Revision(beaconValue.ID)
		_ = system.AISIntervals.Interval(beaconValue.ID)
		_ = system.AISIntervals.Due(beaconValue.ID, at.Add(-time.Minute), at)
		_ = system.AISIntervals.Revision(beaconValue.ID)
		_, _ = system.Sessions.Active(beaconValue.ID)
		_, _ = system.Phases.Program(beaconValue.ID)
		_, _ = system.Phases.Phase(beaconValue.ID, at)
		_ = system.Commands.History(beaconValue.ID)
		_ = system.Commands.NextSequence(beaconValue.ID)
		_, _ = system.Outages.Current(beaconValue.ID)
		_ = system.LeaseAudit.ForBeacon(beaconValue.ID)
		_, _ = system.LeaseAudit.Latest(beaconValue.ID)
	}
	programs := system.Programs.List()
	sessions := system.Sessions.List()
	for _, session := range sessions {
		message, _, err := system.Encoder.Encode(session)
		if err == nil {
			_ = aisaton.FormatTimestamp(message)
			_ = aisaton.ValidateTimestamp(message, session.StartedAt.Add(-time.Hour))
			_ = system.Encoder.Sequence(session.Generation)
			for _, program := range programs {
				_ = aisaton.SameTimebase(message, program)
			}
		}
		_, _ = system.Operations.Get(session.OperationID)
	}
	for _, alertValue := range system.Lifecycle.List() {
		_, _ = system.Lifecycle.Get(alertValue.ID)
		_, _ = system.Warnings.Get(alertValue.ID)
	}
	for _, deploymentID := range system.LampFeedbacks.DistinctDeployments() {
		feedbacks := system.LampFeedbacks.Member(deploymentID)
		_ = system.LampFeedbacks.Confirmed(deploymentID)
		for _, feedback := range feedbacks {
			receipt := backhaul.Receipt{TransportID: feedback.TransportID, DeploymentID: feedback.DeploymentID, DeviceSequence: feedback.DeviceSequence}
			_ = system.Receipts.Mirrors(receipt)
		}
		_, _ = system.LampDriver.Latest(deploymentID)
		_, _ = system.LampCommands.Latest(deploymentID)
		_ = system.LampCommands.History(deploymentID)
		_, _ = system.LampPhases.Get(deploymentID)
		_ = system.LampTransport.Sequence(deploymentID)
	}
	for _, program := range programs {
		_ = program.Phase(at)
	}
	frames := system.ClockHistory.Frames()
	clocks := system.ClockHistory.Snapshots()
	_, _ = system.ClockHistory.LastLocked()
	_ = system.ClockHistory.Between(at.Add(-24*time.Hour), at.Add(time.Hour))
	_, _ = system.Clocks.AtOrBefore(at)
	for _, revision := range system.Clocks.Revisions() {
		_, _ = system.Clocks.Get(revision)
	}
	for _, membership := range system.Memberships.Active("default") {
		_ = membership
	}
	_ = system.Memberships.Deployments("default")
	for _, segment := range system.Segments.List() {
		_, _ = system.Segments.Get(segment.ID)
	}
	for _, program := range programs {
		_, _ = system.Activator.Status(string(program.ID))
	}
	for _, outbound := range system.Sender.Sent() {
		_ = outbound
	}
	_ = system.AISRecovery.Started()
	_ = system.AISRecovery.Pending()
	_ = system.Drift.ActiveWarnings()
	_ = system.Holdover.State()
	_ = system.PowerCoordinator.ConsumerCount()
	_ = system.LampDriver.Timeout()
	_ = system.LampFeedbacks.TransportCount()
	_ = lamp.PhaseError(0, 0)
	_ = system.Recovery.Ready()
	_ = system.Snapshots.Exists("runtime")
	_ = system.Aliases.Snapshot()
	_ = beacon.BuildRecoveryPlan(deployments, system.Aliases.Snapshot(), states)
	qualityErr := system.Quality.Validate()
	quality := position.MergeQuality(position.QualityResult{Accepted: qualityErr == nil}, position.QualityResult{Accepted: true})
	return map[string]any{
		"deployments": len(deployments), "positions": positionCount, "track_length_m": trackLength,
		"clock_frames": len(frames), "clock_snapshots": len(clocks), "lamp_transports": system.LampFeedbacks.TransportCount(),
		"queued_recovery_sessions": system.AISRecovery.Pending(), "sender_messages": len(system.Sender.Sent()),
		"quality_ready": quality.Accepted, "aliases": len(system.Aliases.Snapshot()),
	}
}

func inspectBoundary(anchor model.Anchor, latitude, longitude float64) bool {
	boundary := position.Boundary{Latitude: anchor.Latitude, Longitude: anchor.Longitude, RadiusM: anchor.RadiusM}
	return boundary.Contains(latitude, longitude)
}
