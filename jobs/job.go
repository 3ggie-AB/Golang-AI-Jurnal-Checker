package jobs

type Status string

const (
	Pending Status = "pending"
	Running Status = "running"
	Success Status = "success"
	Failed  Status = "failed"
)

type Job struct {
	ID      string
	Status  Status
	Message string
	Progress int64
	Updates  chan Job
}
