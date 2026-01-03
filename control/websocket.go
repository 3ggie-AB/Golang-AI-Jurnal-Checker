package control

import (
	"journal-checker/jobs"
	"github.com/gofiber/websocket/v2"
)

func JournalWS(c *websocket.Conn) {
	jobID := c.Params("job_id")

	jobs.Store.RLock()
	job, ok := jobs.Store.Data[jobID]
	jobs.Store.RUnlock()

	if !ok {
		_ = c.WriteJSON(map[string]any{
			"status":  "failed",
			"message": "Job tidak ditemukan",
			"progress": 100,
		})
		return
	}

	// loop nunggu update, bukan polling
	for update := range job.Updates {
		if err := c.WriteJSON(map[string]any{
			"status":   update.Status,
			"message":  update.Message,
			"progress": update.Progress,
		}); err != nil {
			// client disconnect
			return
		}

		if update.Status == jobs.Success || update.Status == jobs.Failed {
			return
		}
	}
}
