package position

import (
	"fmt"
	"time"

	"github.com/wyw14/cry-124/internal/model"
)

type QualityPolicy struct {
	MaximumAccuracyM float64       `json:"maximum_accuracy_m"`
	MaximumAge       time.Duration `json:"maximum_age"`
	FutureTolerance  time.Duration `json:"future_tolerance"`
}

type QualityResult struct {
	Accepted bool     `json:"accepted"`
	Reasons  []string `json:"reasons"`
}

func DefaultQualityPolicy() QualityPolicy {
	return QualityPolicy{MaximumAccuracyM: 25, MaximumAge: 24 * time.Hour, FutureTolerance: 2 * time.Minute}
}

func (policy QualityPolicy) Evaluate(observation model.PositionObservation, now time.Time) QualityResult {
	reasons := make([]string, 0)
	if observation.AccuracyM <= 0 || observation.AccuracyM > policy.MaximumAccuracyM {
		reasons = append(reasons, "accuracy_outside_policy")
	}
	if observation.CapturedAt.Before(now.Add(-policy.MaximumAge)) {
		reasons = append(reasons, "observation_too_old")
	}
	if observation.CapturedAt.After(now.Add(policy.FutureTolerance)) {
		reasons = append(reasons, "observation_from_future")
	}
	if observation.Latitude < -90 || observation.Latitude > 90 || observation.Longitude < -180 || observation.Longitude > 180 {
		reasons = append(reasons, "coordinate_out_of_range")
	}
	return QualityResult{Accepted: len(reasons) == 0, Reasons: reasons}
}

func (policy QualityPolicy) Validate() error {
	if policy.MaximumAccuracyM <= 0 {
		return fmt.Errorf("maximum accuracy must be positive")
	}
	if policy.MaximumAge <= 0 || policy.FutureTolerance < 0 {
		return fmt.Errorf("quality time windows are invalid")
	}
	return nil
}

func MergeQuality(primary, fallback QualityResult) QualityResult {
	if primary.Accepted {
		return primary
	}
	reasons := append([]string(nil), primary.Reasons...)
	reasons = append(reasons, fallback.Reasons...)
	return QualityResult{Accepted: fallback.Accepted, Reasons: reasons}
}
