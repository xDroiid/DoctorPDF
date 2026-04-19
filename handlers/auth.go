package handlers

import (
	"net/http"
	"sync"

	"doctor-pdf/backend/logger"
	"doctor-pdf/backend/utils"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

// User defines the schema for our in-memory user
type User struct {
	ID       string
	Email    string
	Password string
}

// In-Memory map to act as our database for now
var (
	usersStore = make(map[string]User)
	storeMutex sync.RWMutex
)

type SignupRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

func Signup(c *gin.Context) {
	var req SignupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request or missing fields"})
		return
	}

	storeMutex.Lock()
	defer storeMutex.Unlock()

	// Check if user already exists
	for _, u := range usersStore {
		if u.Email == req.Email {
			c.JSON(http.StatusConflict, gin.H{"error": "Email already registered"})
			return
		}
	}

	// Hash the password securely
	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		logger.Log.Error("Failed to hash password", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
		return
	}

	// Generate UUID and create user
	userID := uuid.New().String()
	user := User{
		ID:       userID,
		Email:    req.Email,
		Password: hashedPassword,
	}
	usersStore[userID] = user

	c.JSON(http.StatusCreated, gin.H{
		"message": "User registered successfully",
		"user_id": userID,
	})
}

func Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request or missing fields"})
		return
	}

	storeMutex.RLock()
	var foundUser User
	var exists bool
	for _, u := range usersStore {
		if u.Email == req.Email {
			foundUser = u
			exists = true
			break
		}
	}
	storeMutex.RUnlock()

	// Verify existence and password hash
	if !exists || !utils.CheckPasswordHash(req.Password, foundUser.Password) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
		return
	}

	// Generate secure JWT token
	token, err := utils.GenerateToken(foundUser.ID)
	if err != nil {
		logger.Log.Error("Failed to generate token", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Login successful",
		"token":   token,
	})
}
