package lease

import (
	"sync"
	"testing"
	"time"

	"github.com/wyw14/cry-124/internal/model"
)

func TestConcurrentShoreTakeoversKeepSingleControlOwner(t *testing.T) {
	manager := NewControlManager()
	beaconID := model.BeaconID("beacon-parallel")
	start := make(chan struct{})
	results := make(chan model.ControlLease, 2)
	errors := make(chan error, 2)
	var wait sync.WaitGroup
	for _, owner := range []string{"east-shore", "west-shore"} {
		owner := owner
		wait.Add(1)
		go func() {
			defer wait.Done()
			<-start
			value, err := manager.Acquire(model.TakeoverRequest{BeaconID: beaconID, Owner: owner, TTL: time.Minute}, time.Unix(100, 0))
			results <- value
			errors <- err
		}()
	}
	close(start)
	wait.Wait()
	close(results)
	close(errors)
	successes := 0
	owners := make(map[string]bool)
	for err := range errors {
		if err == nil {
			successes++
		}
	}
	for value := range results {
		if value.Owner != "" {
			owners[value.Owner] = true
		}
	}
	current, ok := manager.Current(beaconID, time.Unix(101, 0))
	if !ok || current.Owner == "" {
		t.Fatal("expected one active control owner")
	}
	if successes != 1 || len(owners) != 1 {
		t.Fatalf("expected one successful owner, got successes=%d owners=%v", successes, owners)
	}
}
