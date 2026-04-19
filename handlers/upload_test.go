package handlers_test

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"doctor-pdf/backend/handlers"
	"doctor-pdf/backend/middleware"
	"doctor-pdf/backend/utils"

	"github.com/gin-gonic/gin"
)

func setupRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	
	// Apply Auth Middleware for protected routes
	protected := r.Group("/")
	protected.Use(middleware.AuthRequired())
	protected.POST("/upload", handlers.UploadPDF)
	
	return r
}

func getValidToken() string {
	os.Setenv("JWT_SECRET", "testsecret")
	token, _ := utils.GenerateToken("test-user-id")
	return token
}

func TestUploadNoAuth(t *testing.T) {
	r := setupRouter()
	
	req, _ := http.NewRequest("POST", "/upload", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("Expected 401 Unauthorized, got %d", w.Code)
	}
}

func TestUploadInvalidFileType(t *testing.T) {
	r := setupRouter()
	token := getValidToken()

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	
	// Create a fake text file
	part, _ := writer.CreateFormFile("file", "test.txt")
	part.Write([]byte("This is not a PDF"))
	writer.Close()

	req, _ := http.NewRequest("POST", "/upload", body)
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected 400 Bad Request for non-PDF, got %d", w.Code)
	}
}

func TestUploadEmptyFile(t *testing.T) {
	r := setupRouter()
	token := getValidToken()

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	
	part, _ := writer.CreateFormFile("file", "empty.pdf")
	part.Write([]byte{})
	writer.Close()

	req, _ := http.NewRequest("POST", "/upload", body)
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected 200 OK for empty file, got %d", w.Code)
	}
}

func TestUploadFileTooLarge(t *testing.T) {
	r := setupRouter()
	token := getValidToken()

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	
	part, _ := writer.CreateFormFile("file", "large.pdf")
	// Generate exactly 1 byte larger than the MaxFileSize (10MB)
	largeData := make([]byte, handlers.MaxFileSize+1)
	part.Write(largeData)
	writer.Close()

	req, _ := http.NewRequest("POST", "/upload", body)
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	// Expect 413 Payload Too Large
	if w.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("Expected 413 Payload Too Large, got %d", w.Code)
	}
}
