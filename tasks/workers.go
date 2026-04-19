package tasks

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"doctor-pdf/backend/config"
	"doctor-pdf/backend/logger"
	"doctor-pdf/backend/services"
	"github.com/hibiken/asynq"
	"go.uber.org/zap"
)

const (
	TypeMergePDF     = "pdf:merge"
	TypeSplitPDF     = "pdf:split"
	TypeCompressPDF  = "pdf:compress"
	TypeConvertDocx  = "pdf:convert_docx"
	TypeConvertImage = "pdf:convert_image"
)

// Payloads
type MergePayload struct {
	UserID    string   `json:"user_id"`
	Filenames []string `json:"filenames"`
	OutPath   string   `json:"out_path"`
}

type SingleFilePayload struct {
	UserID   string `json:"user_id"`
	Filename string `json:"filename"`
	InPath   string `json:"in_path"`
	OutPath  string `json:"out_path"`
}

// NewMux creates a new multiplexer for background tasks
func NewMux() *asynq.ServeMux {
	mux := asynq.NewServeMux()
	mux.HandleFunc(TypeMergePDF, HandleMergeTask)
	mux.HandleFunc(TypeSplitPDF, HandleSplitTask)
	mux.HandleFunc(TypeCompressPDF, HandleCompressTask)
	mux.HandleFunc(TypeConvertDocx, HandleConvertDocxTask)
	mux.HandleFunc(TypeConvertImage, HandleConvertImageTask)
	return mux
}

func HandleMergeTask(ctx context.Context, t *asynq.Task) error {
	var p MergePayload
	if err := json.Unmarshal(t.Payload(), &p); err != nil {
		return fmt.Errorf("json.Unmarshal failed: %v", err)
	}

	var inputPaths []string
	for _, fname := range p.Filenames {
		inputPaths = append(inputPaths, filepath.Join("uploads", p.UserID, fname))
	}

	if err := services.MergePDFs(p.OutPath, inputPaths); err != nil {
		logger.Log.Error("Merge PDF job failed", zap.Error(err))
		return err
	}
	return nil
}

func HandleSplitTask(ctx context.Context, t *asynq.Task) error {
	var p SingleFilePayload
	if err := json.Unmarshal(t.Payload(), &p); err != nil {
		return fmt.Errorf("json.Unmarshal failed: %v", err)
	}
	os.MkdirAll(p.OutPath, os.ModePerm)
	if err := services.SplitPDF(p.InPath, p.OutPath); err != nil {
		return err
	}
	return nil
}

func HandleCompressTask(ctx context.Context, t *asynq.Task) error {
	var p SingleFilePayload
	if err := json.Unmarshal(t.Payload(), &p); err != nil {
		return fmt.Errorf("json.Unmarshal failed: %v", err)
	}
	if err := services.CompressPDF(p.InPath, p.OutPath); err != nil {
		return err
	}
	return nil
}

func HandleConvertDocxTask(ctx context.Context, t *asynq.Task) error {
	var p SingleFilePayload
	if err := json.Unmarshal(t.Payload(), &p); err != nil {
		return fmt.Errorf("json.Unmarshal failed: %v", err)
	}
	if err := services.ConvertToDocx(p.InPath, p.OutPath); err != nil {
		return err
	}
	return nil
}

func HandleConvertImageTask(ctx context.Context, t *asynq.Task) error {
	var p SingleFilePayload
	if err := json.Unmarshal(t.Payload(), &p); err != nil {
		return fmt.Errorf("json.Unmarshal failed: %v", err)
	}
	if err := services.ConvertToImage(p.InPath, p.OutPath); err != nil {
		return err
	}
	return nil
}

func StartWorkerServer() {
	if config.AsynqClient == nil {
		logger.Log.Warn("Skipping Asynq worker start (Redis not configured)")
		return
	}

	srv := asynq.NewServer(
		config.RedisOpt,
		asynq.Config{
			Concurrency: 5, // Process up to 5 PDFs concurrently
		},
	)

	mux := NewMux()

	go func() {
		if err := srv.Run(mux); err != nil {
			logger.Log.Fatal("Could not run Asynq server", zap.Error(err))
		}
	}()
}
