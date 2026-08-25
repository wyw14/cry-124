package model

import "time"

type ProgramState string

const (
	ProgramStaged     ProgramState = "staged"
	ProgramArmed      ProgramState = "armed"
	ProgramActive     ProgramState = "active"
	ProgramSuperseded ProgramState = "superseded"
)

type ClockSnapshot struct {
	Revision RevisionID    `json:"revision"`
	Instant  time.Time     `json:"instant"`
	Offset   time.Duration `json:"offset"`
	Source   string        `json:"source"`
	RawWeek  uint16        `json:"raw_week"`
	FullWeek uint64        `json:"full_week"`
}

type FlashProgram struct {
	ID          RevisionID    `json:"id"`
	Name        string        `json:"name"`
	Period      time.Duration `json:"period"`
	On          time.Duration `json:"on"`
	Intensity   int           `json:"intensity"`
	State       ProgramState  `json:"state"`
	Clock       ClockSnapshot `json:"clock"`
	Generation  uint64        `json:"generation"`
	ActivatedAt time.Time     `json:"activated_at"`
}

type ActivationResult struct {
	ProgramID     RevisionID     `json:"program_id"`
	Required      int            `json:"required"`
	Confirmed     int            `json:"confirmed"`
	Completed     bool           `json:"completed"`
	Missing       []DeploymentID `json:"missing"`
	Feedback      []LampFeedback `json:"feedback"`
	ClockRevision RevisionID     `json:"clock_revision"`
}

func (program FlashProgram) Phase(at time.Time) time.Duration {
	if program.Period <= 0 {
		return 0
	}
	elapsed := at.Sub(program.Clock.Instant) + program.Clock.Offset
	phase := elapsed % program.Period
	if phase < 0 {
		phase += program.Period
	}
	return phase
}
