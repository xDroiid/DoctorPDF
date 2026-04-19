package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"doctor-pdf/backend/config"
	"doctor-pdf/backend/logger"
	"doctor-pdf/backend/services"
	"doctor-pdf/backend/tasks"
	"doctor-pdf/backend/utils"

	"github.com/gin-gonic/gin"
	"github.com/hibiken/asynq"
	"go.uber.org/zap"
)

type MergeRequest struct {
	Filenames []string `json:"filenames" binding:"required"`
}

type SingleFileRequest struct {
	Filename string `json:"filename" binding:"required"`
}

func getPaths(userID, filename string) (string, string) {
	inputPath := filepath.Join("uploads", userID, filename)
	processedDir := filepath.Join("processed", userID)
	return inputPath, processedDir
}

func enqueueJob(c *gin.Context, taskType string, payload interface{}) {
	if config.AsynqClient == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Background jobs are not configured (Redis missing)"})
		return
	}

	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create job payload"})
		return
	}

	task := asynq.NewTask(taskType, payloadBytes)
	info, err := config.AsynqClient.Enqueue(task)
	if err != nil {
		logger.Log.Error("Failed to enqueue job", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to enqueue job"})
		return
	}

	c.JSON(http.StatusAccepted, gin.H{
		"message": "Job enqueued successfully",
		"job_id":  info.ID,
	})
}

// PreviewPDF returns a generated thumbnail of the first page of the PDF.
// Previews remain synchronous as they are fast.
func PreviewPDF(c *gin.Context) {
	userID := c.GetString("user_id")
	filename := c.Param("filename")

	inputPath, processedDir := getPaths(userID, filename)
	if _, err := os.Stat(inputPath); os.IsNotExist(err) {
		c.JSON(http.StatusNotFound, gin.H{"error": "File not found"})
		return
	}

	previewFilename := fmt.Sprintf("preview_%s.jpg", strings.TrimSuffix(filename, filepath.Ext(filename)))
	previewPath := filepath.Join(processedDir, previewFilename)

	if _, err := os.Stat(previewPath); os.IsNotExist(err) {
		os.MkdirAll(processedDir, os.ModePerm)
		if err := services.ExtractFirstPageImage(inputPath, previewPath); err != nil {
			logger.Log.Error("Failed to generate preview", zap.Error(err))
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate preview"})
			return
		}
	}

	c.File(previewPath)
}

func MergePDFs(c *gin.Context) {
	userID := c.GetString("user_id")
	var req MergeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	processedDir := filepath.Join("processed", userID)
	os.MkdirAll(processedDir, os.ModePerm)

	for _, fname := range req.Filenames {
		path := filepath.Join("uploads", userID, fname)
		if _, err := os.Stat(path); os.IsNotExist(err) {
			c.JSON(http.StatusNotFound, gin.H{"error": fmt.Sprintf("File not found: %s", fname)})
			return
		}
	}

	outFilename := utils.GenerateUniqueFilename("merged.pdf")
	outPath := filepath.Join(processedDir, outFilename)

	payload := tasks.MergePayload{
		UserID:    userID,
		Filenames: req.Filenames,
		OutPath:   outPath,
	}
	enqueueJob(c, tasks.TypeMergePDF, payload)
}

func SplitPDF(c *gin.Context) {
	userID := c.GetString("user_id")
	var req SingleFileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	inputPath, processedDir := getPaths(userID, req.Filename)
	if _, err := os.Stat(inputPath); os.IsNotExist(err) {
		c.JSON(http.StatusNotFound, gin.H{"error": "File not found"})
		return
	}

	splitFolderName := strings.TrimSuffix(req.Filename, filepath.Ext(req.Filename)) + "_split"
	splitDirPath := filepath.Join(processedDir, splitFolderName)

	payload := tasks.SingleFilePayload{
		UserID:   userID,
		Filename: req.Filename,
		InPath:   inputPath,
		OutPath:  splitDirPath,
	}
	enqueueJob(c, tasks.TypeSplitPDF, payload)
}

func CompressPDF(c *gin.Context) {
	userID := c.GetString("user_id")
	var req SingleFileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	inputPath, processedDir := getPaths(userID, req.Filename)
	if _, err := os.Stat(inputPath); os.IsNotExist(err) {
		c.JSON(http.StatusNotFound, gin.H{"error": "File not found"})
		return
	}

	os.MkdirAll(processedDir, os.ModePerm)
	outFilename := utils.GenerateUniqueFilename("compressed_" + req.Filename)
	outPath := filepath.Join(processedDir, outFilename)

	payload := tasks.SingleFilePayload{
		UserID:   userID,
		Filename: req.Filename,
		InPath:   inputPath,
		OutPath:  outPath,
	}
	enqueueJob(c, tasks.TypeCompressPDF, payload)
}

func ConvertToDocx(c *gin.Context) {
	userID := c.GetString("user_id")
	var req SingleFileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	inputPath, processedDir := getPaths(userID, req.Filename)
	if _, err := os.Stat(inputPath); os.IsNotExist(err) {
		c.JSON(http.StatusNotFound, gin.H{"error": "File not found"})
		return
	}

	os.MkdirAll(processedDir, os.ModePerm)
	payload := tasks.SingleFilePayload{
		UserID:   userID,
		Filename: req.Filename,
		InPath:   inputPath,
		OutPath:  processedDir, // libreoffice drops it in the directory
	}
	enqueueJob(c, tasks.TypeConvertDocx, payload)
}

func ConvertToImage(c *gin.Context) {
	userID := c.GetString("user_id")
	var req SingleFileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	inputPath, processedDir := getPaths(userID, req.Filename)
	if _, err := os.Stat(inputPath); os.IsNotExist(err) {
		c.JSON(http.StatusNotFound, gin.H{"error": "File not found"})
		return
	}

	imgFolderName := strings.TrimSuffix(req.Filename, filepath.Ext(req.Filename)) + "_images"
	imgDirPath := filepath.Join(processedDir, imgFolderName)
	outPattern := filepath.Join(imgDirPath, "page_%03d.jpg")

	payload := tasks.SingleFilePayload{
		UserID:   userID,
		Filename: req.Filename,
		InPath:   inputPath,
		OutPath:  outPattern,
	}
	enqueueJob(c, tasks.TypeConvertImage, payload)
}
