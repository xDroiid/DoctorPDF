package handlers

import (
	"net/http"

	"doctor-pdf/backend/config"
	"github.com/gin-gonic/gin"
)

// CheckJobStatus polls the Redis task queue to see if a job has completed.
func CheckJobStatus(c *gin.Context) {
	jobID := c.Param("id")

	if config.AsynqInspector == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Job inspector not configured"})
		return
	}

	info, err := config.AsynqInspector.GetTaskInfo("default", jobID)
	if err != nil {
		// It might be archived, processed and deleted, or invalid
		// For simplicity, if we can't find it, we'll try to check the archive queue
		info, err = config.AsynqInspector.GetTaskInfo("archive", jobID)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Job not found"})
			return
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"job_id": jobID,
		"status": info.State.String(), // "pending", "active", "completed", "failed"
		"type":   info.Type,
	})
}
