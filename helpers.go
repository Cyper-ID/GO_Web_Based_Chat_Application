package main

import (
	"crypto/rand"
	"fmt"
	"time"
)

// GenerateID generates a random unique ID
func GenerateID() string {
	b := make([]byte, 8)
	rand.Read(b)
	return fmt.Sprintf("%x", b)
}

// ValidateUsername checks if username is valid
func ValidateUsername(username string) bool {
	if len(username) < 3 || len(username) > 20 {
		return false
	}

	// Basic validation - can be extended
	for _, ch := range username {
		if !((ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') ||
			(ch >= '0' && ch <= '9') || ch == '_' || ch == '-') {
			return false
		}
	}
	return true
}

// GetTimestamp returns current time in HH:MM:SS format
func GetTimestamp() string {
	return time.Now().Format("15:04:05")
}
