package handlers

import (
	"io"
	"net/http"
	"os"
	"path/filepath"

	"doctor-pdf/backend/config"
	"doctor-pdf/backend/logger"
	"doctor-pdf/backend/utils"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func importConfig(c *gin.Context, userID string) {
	if config.RedisClient != nil {
		config.RedisClient.Del(c.Request.Context(), "files:"+userID)
	}
}

const MaxFileSize = 10 << 20 // 10MB

func UploadPDF(c *gin.Context) {
	// Extract user ID from the authenticated context
	userID := c.GetString("user_id")
	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "user_id is required"})
		return
	}

	// Use MultipartReader to read the form progressively (Streaming).
	// This ensures the entire file isn't loaded into RAM.
	reader, err := c.Request.MultipartReader()
	if err != nil {
		logger.Log.Error("Failed to get multipart reader", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid form data"})
		return
	}

	for {
		part, err := reader.NextPart()
		if err == io.EOF {
			break // End of multipart form
		}
		if err != nil {
			logger.Log.Error("Error reading multipart", zap.Error(err))
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error reading upload"})
			return
		}

		// We look for the "file" form field
		if part.FormName() == "file" {
			// Basic PDF validation
			if filepath.Ext(part.FileName()) != ".pdf" {
				c.JSON(http.StatusBadRequest, gin.H{"error": "Only PDF files are allowed"})
				return
			}

			fileName := utils.GenerateUniqueFilename(part.FileName())
			uploadDir := filepath.Join("uploads", userID)
			processedDir := filepath.Join("processed", userID)

			// Create required directories on the fly
			if err := os.MkdirAll(uploadDir, os.ModePerm); err != nil {
				logger.Log.Error("Failed to create upload directory", zap.Error(err))
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
				return
			}
			if err := os.MkdirAll(processedDir, os.ModePerm); err != nil {
				logger.Log.Error("Failed to create processed directory", zap.Error(err))
			}

			filePath := filepath.Join(uploadDir, fileName)
			outFile, err := os.Create(filePath)
			if err != nil {
				logger.Log.Error("Failed to create file on disk", zap.Error(err))
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
				return
			}
			defer outFile.Close()

			// Stream chunk by chunk with an absolute size limit of 10MB
			limitedReader := io.LimitReader(part, MaxFileSize+1)
			written, err := io.Copy(outFile, limitedReader)
			if err != nil {
				logger.Log.Error("Failed to save file stream", zap.Error(err))
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save file"})
				return
			}

			if written > MaxFileSize {
				// File exceeds limit, clean up the partially written file
				outFile.Close()
				os.Remove(filePath)
				logger.Log.Warn("Upload rejected: File size exceeds 10MB limit")
				c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "File size exceeds 10MB limit"})
				return
			}

			// Invalidate Cache
			importConfig(c, userID) // (Inline invalidation)
			
			logger.Log.Info("File uploaded successfully via stream", zap.String("filepath", filePath))
			c.JSON(http.StatusOK, gin.H{
				"message":  "File uploaded successfully",
				"filename": fileName,
				"path":     filePath,
			})
			return
		}
	}

	c.JSON(http.StatusBadRequest, gin.H{"error": "No file found in the request"})
}
