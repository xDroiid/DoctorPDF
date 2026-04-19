package utils

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"path/filepath"
	"time"
)

// GenerateUniqueFilename creates a time-based UUID-like filename
// to ensure files are not overwritten while preserving the original extension.
func GenerateUniqueFilename(originalName string) string {
	ext := filepath.Ext(originalName)
	bytes := make([]byte, 8)
	if _, err := rand.Read(bytes); err != nil {
		// Fallback if random generator fails
		return fmt.Sprintf("%d%s", time.Now().UnixNano(), ext)
	}
	return fmt.Sprintf("%d-%s%s", time.Now().UnixNano(), hex.EncodeToString(bytes), ext)
}
