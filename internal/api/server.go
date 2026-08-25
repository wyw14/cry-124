package api

import (
	"fmt"
	"net/http"
	"path/filepath"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/wyw14/cry-124/internal/aisaton"
	"github.com/wyw14/cry-124/internal/alert"
	"github.com/wyw14/cry-124/internal/backhaul"
	"github.com/wyw14/cry-124/internal/beacon"
	"github.com/wyw14/cry-124/internal/clock"
	"github.com/wyw14/cry-124/internal/flash"
	"github.com/wyw14/cry-124/internal/journal"
	"github.com/wyw14/cry-124/internal/lamp"
	"github.com/wyw14/cry-124/internal/lease"
	"github.com/wyw14/cry-124/internal/model"
	"github.com/wyw14/cry-124/internal/position"
	"github.com/wyw14/cry-124/internal/power"
	"github.com/wyw14/cry-124/internal/waterway"
)

type System struct {
	Deployments      *beacon.DeploymentRegistry
	History          *beacon.DeploymentHistory
	States           *beacon.StateStore
	Aliases          *beacon.AliasBook
	Positions        *position.Ingester
	Archive          *position.Archive
	Quality          position.QualityPolicy
	Clock            *clock.Service
	Clocks           *clock.SnapshotStore
	ClockHistory     *clock.History
	Holdover         *clock.HoldoverController
	Programs         *flash.ProgramStore
	Phases           *flash.PhaseCache
	LampTransport    *lamp.MemoryTransport
	LampDriver       *lamp.Driver
	LampPhases       *lamp.PhasePlanner
	LampCommands     *lamp.CommandBook
	LampFeedbacks    *lamp.FeedbackIndex
	Memberships      *waterway.MembershipIndex
	Groups           *waterway.ReceiptLedger
	GroupStatus      *waterway.StatusBook
	Segments         *waterway.SegmentRegistry
	Activator        *flash.Activator
	Power            *power.Controller
	Budgets          *power.BudgetStore
	PowerCoordinator *power.Coordinator
	FlashDegrader    *flash.Degrader
	AISIntervals     *aisaton.IntervalPolicy
	Sessions         *aisaton.SessionManager
	Encoder          *aisaton.Encoder
	Warnings         *aisaton.WarningPublisher
	AISRecovery      *aisaton.RecoveryQueue
	Lifecycle        *alert.Lifecycle
	Drift            *alert.DriftService
	Outages          *alert.OutageService
	Leases           *lease.ControlManager
	LeaseAudit       *lease.AuditLog
	Links            *backhaul.FailoverManager
	Receipts         *backhaul.ReceiptStore
	Sender           *backhaul.Sender
	Replayer         *backhaul.Replayer
	Commands         *flash.CommandService
	Journal          *journal.Journal
	Operations       *journal.OperationStore
	Snapshots        *journal.SnapshotStore
	Recovery         *journal.RecoveryCoordinator
}

func NewSystem(dataDir string) (*System, error) {
	journalValue, err := journal.New(filepath.Join(dataDir, "events.jsonl"))
	if err != nil {
		return nil, err
	}
	controller, err := power.NewController(power.DefaultPolicy())
	if err != nil {
		return nil, err
	}
	deployments := beacon.NewDeploymentRegistry()
	states := beacon.NewStateStore()
	leasing := lease.NewControlManager()
	links := backhaul.NewFailoverManager(leasing)
	sender := backhaul.NewSender(links)
	warnings := aisaton.NewWarningPublisher()
	lifecycle := alert.NewLifecycle()
	lampTransport := lamp.NewMemoryTransport(2 * time.Millisecond)
	lampDriver := lamp.NewDriver(lampTransport, 250*time.Millisecond)
	lampPhases := lamp.NewPhasePlanner()
	groups := waterway.NewReceiptLedger()
	groupStatus := waterway.NewStatusBook()
	degrader := flash.NewDegrader()
	intervals := aisaton.NewIntervalPolicy()
	aliases := beacon.NewAliasBook()
	aisRecovery := aisaton.NewRecoveryQueue()
	snapshotStore := journal.NewSnapshotStore(filepath.Join(dataDir, "snapshots"))
	system := &System{
		Deployments: deployments, History: beacon.NewDeploymentHistory(), States: states, Aliases: aliases,
		Positions: position.NewIngester(deployments), Archive: position.NewArchive(), Quality: position.DefaultQualityPolicy(),
		Clock: clock.NewService(10, 2300), Clocks: clock.NewSnapshotStore(), ClockHistory: clock.NewHistory(), Holdover: clock.NewHoldoverController(3 * time.Millisecond),
		Programs: flash.NewProgramStore(), Phases: flash.NewPhaseCache(), LampTransport: lampTransport,
		LampDriver: lampDriver, LampPhases: lampPhases, LampCommands: lamp.NewCommandBook(), LampFeedbacks: lamp.NewFeedbackIndex(),
		Memberships: waterway.NewMembershipIndex(), Groups: groups, GroupStatus: groupStatus, Segments: waterway.NewSegmentRegistry(),
		Activator: flash.NewActivator(lampDriver, lampPhases, groups, groupStatus), Power: controller, Budgets: power.NewBudgetStore(),
		FlashDegrader: degrader, AISIntervals: intervals, PowerCoordinator: power.NewCoordinator(degrader, intervals),
		Sessions: aisaton.NewSessionManager(), Encoder: aisaton.NewEncoder(), Warnings: warnings, AISRecovery: aisRecovery,
		Lifecycle: lifecycle, Drift: alert.NewDriftService(lifecycle, warnings), Outages: alert.NewOutageService(lifecycle),
		Leases: leasing, LeaseAudit: lease.NewAuditLog(), Links: links, Receipts: backhaul.NewReceiptStore(), Sender: sender,
		Replayer: backhaul.NewReplayer(leasing, states), Commands: flash.NewCommandService(leasing, states),
		Journal: journalValue, Operations: journal.NewOperationStore(journalValue), Snapshots: snapshotStore,
	}
	if snapshotStore.Exists("power") {
		var state power.RecoveryState
		if _, err := snapshotStore.Load("power", &state); err != nil {
			return nil, err
		}
		controller.Restore(state)
	}
	system.Recovery = journal.NewRecoveryCoordinator(aliases, aisRecovery, sender)
	return system, nil
}

func NewRouter(system *System) http.Handler {
	router := chi.NewRouter()
	router.Get("/healthz", system.health)
	router.Route("/api", func(router chi.Router) {
		router.Get("/beacons", system.listBeacons)
		router.Post("/beacons", system.createBeacon)
		router.Get("/positions", system.listPositions)
		router.Post("/positions", system.ingestPosition)
		router.Get("/flash-programs", system.listPrograms)
		router.Post("/flash-programs", system.createProgram)
		router.Get("/power", system.listPower)
		router.Post("/power", system.recordPower)
		router.Get("/ais-aton", system.listAISSessions)
		router.Post("/ais-aton", system.startAISSession)
		router.Get("/alerts", system.listAlerts)
		router.Get("/control-leases", system.listControlLeases)
		router.Post("/control-leases", system.takeControl)
	})
	return router
}

func (system *System) appendEvent(stream, kind string, value any, at time.Time) error {
	event, err := model.NewEvent(stream, kind, value, at)
	if err != nil {
		return err
	}
	if _, err := system.Journal.Append(event); err != nil {
		return fmt.Errorf("persist %s: %w", kind, err)
	}
	if _, err := system.Snapshots.Save("runtime", map[string]any{"stream": stream, "kind": kind, "at": at.UTC()}, at); err != nil {
		return fmt.Errorf("save runtime snapshot: %w", err)
	}
	return nil
}

func (system *System) Close() {
	system.Sender.Stop()
}
