package main

import (
	"time"

	"doctor-pdf/backend/config"
	"doctor-pdf/backend/handlers"
	"doctor-pdf/backend/logger"
	"doctor-pdf/backend/middleware"
	"doctor-pdf/backend/tasks"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func main() {
	// Initialize configurations and clients
	logger.InitLogger()
	defer logger.Sync()

	config.InitRedis()
	tasks.StartWorkerServer()

	// Create a new Gin router without the default logger middleware
	r := gin.New()

	// Use our custom middlewares and Gin's built-in recovery
	r.Use(gin.Recovery())
	r.Use(middleware.Logger())
	r.Use(middleware.ErrorHandler())

	// Health check route
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "healthy",
		})
	})

	// API Routes
	api := r.Group("/api")
	{
		// Auth Routes
		auth := api.Group("/auth")
		{
			auth.POST("/signup", handlers.Signup)
			auth.POST("/login", handlers.Login)
		}

		// Protected Routes
		protected := api.Group("/")
		protected.Use(middleware.AuthRequired())
		{
			// User Control Panel Routes (File Management & History)
			protected.GET("/files", handlers.ListFiles)
			protected.DELETE("/file/:id", handlers.DeleteFile)
			protected.GET("/file/:id/download", handlers.DownloadFile)
			protected.GET("/jobs/:id", handlers.CheckJobStatus)

			// Upload route (no longer requires :user_id param)
			// Apply heavy rate-limiting to upload: 10 requests per minute
			protected.POST("/upload", middleware.RateLimit(10, time.Minute), handlers.UploadPDF)
			
			// PDF Processing Routes (no longer requires :user_id param)
			// Rate limited: 5 PDF actions per minute
			pdf := protected.Group("/pdf")
			pdf.Use(middleware.RateLimit(5, time.Minute))
			{
				pdf.GET("/preview/:filename", handlers.PreviewPDF)
				pdf.POST("/merge", handlers.MergePDFs)
				pdf.POST("/split", handlers.SplitPDF)
				pdf.POST("/compress", handlers.CompressPDF)
				pdf.POST("/convert/docx", handlers.ConvertToDocx)
				pdf.POST("/convert/image", handlers.ConvertToImage)
			}
		}
	}

	logger.Log.Info("Server is starting on port 8080")
	if err := r.Run(":8080"); err != nil {
		logger.Log.Fatal("Failed to start server", zap.Error(err))
	}
}
