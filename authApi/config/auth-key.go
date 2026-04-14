package config

import (
	"crypto/rand"
	"encoding/base64"
	"log"
)

func GenerateRandomKey() string {
	// 	This creates a slice of 32 bytes
	// 1 byte = 8 bits
	// 32 bytes = 256-bit key
	bytes := make([]byte, 32)

	// rand.Read() fills the slice with cryptographically secure random values
	// Comes from: crypto/rand (important for security)
	_, err := rand.Read(bytes)

	if err != nil {
		log.Fatal("Failed to generate key", err)
	}

	return base64.URLEncoding.EncodeToString(bytes)
}
