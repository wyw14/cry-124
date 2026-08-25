package flash

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/wyw14/cry-124/internal/lamp"
	"github.com/wyw14/cry-124/internal/model"
	"github.com/wyw14/cry-124/internal/waterway"
)

type Activator struct {
	driver   *lamp.Driver
	planner  *lamp.PhasePlanner
	ledger   *waterway.ReceiptLedger
	statuses *waterway.StatusBook
}

func NewActivator(driver *lamp.Driver, planner *lamp.PhasePlanner, ledger *waterway.ReceiptLedger, statuses *waterway.StatusBook) *Activator {
	return &Activator{driver: driver, planner: planner, ledger: ledger, statuses: statuses}
}

func (activator *Activator) Activate(ctx context.Context, group waterway.SyncGroup, program model.FlashProgram, at time.Time) (model.ActivationResult, error) {
	if err := activator.ledger.Configure(group); err != nil {
		return model.ActivationResult{}, err
	}
	feedbacks := make([]model.LampFeedback, 0, len(group.Members))
	var mu sync.Mutex
	var wait sync.WaitGroup
	for _, deploymentID := range group.Members {
		deploymentID := deploymentID
		wait.Add(1)
		go func() {
			defer wait.Done()
			binding, err := activator.planner.Bind(deploymentID, program, at)
			if err != nil {
				return
			}
			command := activator.planner.Command(binding, program.Intensity, program.Generation)
			feedback, sendErr := activator.driver.Set(ctx, deploymentID, command)
			if sendErr != nil {
				feedback.DeploymentID = deploymentID
				feedback.TimedOut = true
			}
			mu.Lock()
			feedbacks = append(feedbacks, feedback)
			mu.Unlock()
			_, _, _ = activator.ledger.Record(group.ID, feedback)
		}()
	}
	wait.Wait()
	missing, err := activator.ledger.Missing(group.ID)
	if err != nil {
		return model.ActivationResult{}, err
	}
	confirmed := len(group.Members) - len(missing)
	status := waterway.BuildStatus(group, confirmed, missing, at)
	activator.statuses.Update(status)
	result := model.ActivationResult{
		ProgramID: program.ID, Required: group.Quorum, Confirmed: confirmed,
		Completed: confirmed >= group.Quorum, Missing: missing, Feedback: feedbacks, ClockRevision: program.Clock.Revision,
	}
	if !result.Completed {
		return result, fmt.Errorf("flash activation incomplete: confirmed %d of required %d", confirmed, group.Quorum)
	}
	return result, nil
}

func (activator *Activator) Status(groupID string) (waterway.GroupStatus, bool) {
	return activator.statuses.Get(groupID)
}
