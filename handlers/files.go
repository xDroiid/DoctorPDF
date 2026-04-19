package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"doctor-pdf/backend/config"
	"doctor-pdf/backend/logger"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type FileInfo struct {
	ID        string    `json:"id"`        // This is the filename, used as ID
	Name      string    `json:"name"`      // This is the filename
	Type      string    `json:"type"`      // "upload" or "processed"
	Size      int64     `json:"size"`      // bytes
	CreatedAt time.Time `json:"created_at"`
}

// ListFiles returns a combined list of all uploaded and processed files for the authenticated user.
func ListFiles(c *gin.Context) {
	userID := c.GetString("user_id")

	cacheKey := "files:" + userID

	// Check Cache
	if config.RedisClient != nil {
		if val, err := config.RedisClient.Get(context.Background(), cacheKey).Result(); err == nil {
			var cachedFiles []FileInfo
			if err := json.Unmarshal([]byte(val), &cachedFiles); err == nil {
				c.JSON(http.StatusOK, gin.H{"files": cachedFiles, "cached": true})
				return
			}
		}
	}

	uploadsDir := filepath.Join("uploads", userID)
	processedDir := filepath.Join("processed", userID)

	// Initialize as empty slice rather than nil so JSON is [] instead of null
	files := make([]FileInfo, 0)

	// Read uploads
	if entries, err := os.ReadDir(uploadsDir); err == nil {
		for _, entry := range entries {
			if !entry.IsDir() {
				info, _ := entry.Info()
				files = append(files, FileInfo{
					ID:        entry.Name(),
					Name:      entry.Name(),
					Type:      "upload",
					Size:      info.Size(),
					CreatedAt: info.ModTime(),
				})
			}
		}
	}

	// Read processed
	if entries, err := os.ReadDir(processedDir); err == nil {
		for _, entry := range entries {
			if !entry.IsDir() {
				info, _ := entry.Info()
				files = append(files, FileInfo{
					ID:        entry.Name(),
					Name:      entry.Name(),
					Type:      "processed",
					Size:      info.Size(),
					CreatedAt: info.ModTime(),
				})
			}
		}
	}

	// Set Cache
	if config.RedisClient != nil {
		if bytes, err := json.Marshal(files); err == nil {
			config.RedisClient.Set(context.Background(), cacheKey, string(bytes), 2*time.Minute)
		}
	}

	c.JSON(http.StatusOK, gin.H{"files": files, "cached": false})
}

// DeleteFile removes a file from the user's storage by its ID (filename).
func DeleteFile(c *gin.Context) {
	userID := c.GetString("user_id")
	id := c.Param("id")

	uploadPath := filepath.Join("uploads", userID, id)
	processedPath := filepath.Join("processed", userID, id)

	deleted := false

	// Attempt to delete from both locations
	if err := os.Remove(uploadPath); err == nil {
		deleted = true
	} else if !os.IsNotExist(err) {
		logger.Log.Error("Failed to delete upload file", zap.Error(err))
	}

	if err := os.Remove(processedPath); err == nil {
		deleted = true
	} else if !os.IsNotExist(err) {
		logger.Log.Error("Failed to delete processed file", zap.Error(err))
	}

	if !deleted {
		c.JSON(http.StatusNotFound, gin.H{"error": "File not found"})
		return
	}

	// Invalidate Cache
	if config.RedisClient != nil {
		config.RedisClient.Del(context.Background(), "files:"+userID)
	}

	c.JSON(http.StatusOK, gin.H{"message": "File deleted successfully"})
}

// DownloadFile forces the browser to download the file rather than displaying it.
func DownloadFile(c *gin.Context) {
	userID := c.GetString("user_id")
	id := c.Param("id")

	uploadPath := filepath.Join("uploads", userID, id)
	processedPath := filepath.Join("processed", userID, id)

	// If the file exists in the processed directory, serve that
	if _, err := os.Stat(processedPath); err == nil {
		c.FileAttachment(processedPath, id)
		return
	}

	// Fallback to the uploads directory
	if _, err := os.Stat(uploadPath); err == nil {
		c.FileAttachment(uploadPath, id)
		return
	}

	c.JSON(http.StatusNotFound, gin.H{"error": "File not found"})
}
