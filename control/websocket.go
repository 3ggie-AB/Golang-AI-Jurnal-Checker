package control

import (
	"time"

	"journal-checker/jobs"
	"github.com/gofiber/websocket/v2"
)

func JournalWS(c *websocket.Conn) {
	jobID := c.Params("job_id")

	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()

	for range ticker.C {
		jobs.Store.RLock()
		job, ok := jobs.Store.Data[jobID]
		jobs.Store.RUnlock()

		if !ok {
			c.WriteJSON(map[string]any{
				"status":  "failed",
				"message": "Job tidak ditemukan",
				"progress": 100,
			})
			return
		}

		c.WriteJSON(map[string]any{
			"status":   job.Status,
			"message":  job.Message,
			"progress": job.Progress,
		})

		if job.Status == jobs.Success || job.Status == jobs.Failed {
			return
		}
	}
}
