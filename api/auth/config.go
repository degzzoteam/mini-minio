package auth

import (
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

var (
	MaxStorageBytes   int64
	LicenseSecretKeys string
)

// LoadConfig loads environment variables from .env
func LoadConfig() {
	// Load .env file from current directory
	err := godotenv.Load(".env")
	if err != nil {
		log.Println("Warning: .env file not found, using environment variables or defaults")
	}

	// Load LICENSE_SECRET_KEY
	LicenseSecretKeys = strings.TrimSpace(os.Getenv("LICENSE_SECRET_KEY"))
	if LicenseSecretKeys == "" {
		log.Println("Warning: LICENSE_SECRET_KEY not set")
	}

	// Load MAX_STORAGE_BYTES
	raw := strings.TrimSpace(os.Getenv("MAX_STORAGE_BYTES"))
	if raw == "" {
		log.Println("Warning: MAX_STORAGE_BYTES not set, using default 1GB")
		MaxStorageBytes = 1 * 1024 * 1024 * 1024 // 1GB
	} else {
		MaxStorageBytes, err = strconv.ParseInt(raw, 10, 64)
		if err != nil {
			log.Println("Error parsing MAX_STORAGE_BYTES, using default 1GB:", err)
			MaxStorageBytes = 1 * 1024 * 1024 * 1024
		}
	}

	log.Println("MaxStorageBytes:", MaxStorageBytes)
}
