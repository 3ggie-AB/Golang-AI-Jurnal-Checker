package jobs

type Status string

const (
	Pending Status = "pending"
	Running Status = "running"
	Success Status = "success"
	Failed  Status = "failed"
)

type JobInput struct {
	FilePath string
	FileType string
}

type Job struct {
	ID      string
	Status  Status
	Message string
	Progress int64
	Input    JobInput
	Updates  chan Job
}
