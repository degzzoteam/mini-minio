package auth

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const (
	// MaxStorageBytes  = 1 * 1024 * 1024 * 1024
	ListLicenseFile  = LicenseRootDir + "/listlicenses.meta"
	LicenseRootDir   = "config.sys/license"
	LicenseMetaFile  = LicenseRootDir + "/license.meta"
	licenseSecretKey = "SUPER_SECRET_KEY"
)

type StorageLicense struct {
	LicenseID   string    `json:"license_id"`
	Company     string    `json:"company"`
	Version     string    `json:"version"`
	LimitGB     int64     `json:"limit_gb"`
	IssuedAt    time.Time `json:"issued_at"`
	ExpiryTypes string    `json:"expiry_type"`
	ValidUntil  time.Time `json:"valid_until"`
	IsActivated bool      `json:"is_activated"`
	Signature   string    `json:"signature"`
}

// ----------------- Utility -----------------
const LicenseDBPath = "licenses/licenses_db.json"

func EnsureLicenseDir() error {
	return os.MkdirAll(LicenseRootDir, 0o755)
}

// ---- AES Encryption/Decryption ----
func deriveAESKey() []byte {
	hash := sha256.Sum256([]byte(licenseSecretKey))
	return hash[:] // 32 bytes = AES-256 key
}

func encryptData(data []byte) ([]byte, error) {
	block, err := aes.NewCipher(deriveAESKey())
	if err != nil {
		return nil, err
	}
	aesGCM, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonce := make([]byte, aesGCM.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}

	return aesGCM.Seal(nonce, nonce, data, nil), nil
}

func decryptData(encrypted []byte) ([]byte, error) {
	block, err := aes.NewCipher(deriveAESKey())
	if err != nil {
		return nil, err
	}
	aesGCM, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonceSize := aesGCM.NonceSize()
	if len(encrypted) < nonceSize {
		return nil, errors.New("invalid encrypted data")
	}
	nonce, ciphertext := encrypted[:nonceSize], encrypted[nonceSize:]
	return aesGCM.Open(nil, nonce, ciphertext, nil)
}

// ---- License Management ----
func loadLicenseDB() (map[string]bool, error) {
	data, err := os.ReadFile(LicenseDBPath)
	if err != nil {
		if os.IsNotExist(err) {
			return map[string]bool{}, nil
		}
		return nil, err
	}

	db := map[string]bool{}
	if err := json.Unmarshal(data, &db); err != nil {
		return nil, err
	}
	return db, nil
}

func saveLicenseDB(db map[string]bool) error {
	data, err := json.MarshalIndent(db, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(LicenseDBPath, data, 0644)
}

func saveEncryptedLicense(license StorageLicense) error {
	data, err := json.MarshalIndent(license, "", "  ")
	if err != nil {
		return err
	}
	encrypted, err := encryptData(data)
	if err != nil {
		return err
	}
	return os.WriteFile(LicenseMetaFile, encrypted, 0o600)
}

func readEncryptedLicense() (*StorageLicense, error) {
	data, err := os.ReadFile(LicenseMetaFile)
	if err != nil {
		return nil, err
	}
	decrypted, err := decryptData(data)
	if err != nil {
		return nil, err
	}
	var license StorageLicense
	if err := json.Unmarshal(decrypted, &license); err != nil {
		return nil, err
	}
	return &license, nil
}

// Signature
func generateSignature(license StorageLicense) string {
	data := fmt.Sprintf("%d|%s|%s",
		license.LimitGB,
		license.IssuedAt.Format(time.RFC3339),
		license.ValidUntil.Format(time.RFC3339),
	)
	hash := sha256.Sum256([]byte(data + os.Getenv("LICENSE_SECRET_KEY")))
	return hex.EncodeToString(hash[:])
}

func verifySignature(license StorageLicense) bool {
	expected := generateSignature(license)
	return expected == license.Signature
}

// ----------------- HTTP Handlers -----------------

// GenerateStorageLicense creates a signed and encrypted license file.
func GenerateStorageLicense(w http.ResponseWriter, r *http.Request) {
	if err := EnsureLicenseDir(); err != nil {
		http.Error(w, "Failed to initialize license directory", http.StatusInternalServerError)
		return
	}

	// Load license DB
	db, err := loadLicenseDB()
	if err != nil {
		http.Error(w, "Failed to read license database", http.StatusInternalServerError)
		return
	}

	// Parse query params
	limitParam := strings.TrimSpace(r.URL.Query().Get("limit"))
	expiryParam := strings.TrimSpace(r.URL.Query().Get("expiry"))

	// Default fallback (15 GB)
	if MaxStorageBytes == 0 {
		MaxStorageBytes = 15 * 1024 * 1024 * 1024
	}

	// Parse storage limit
	var limitGB int64
	switch strings.ToLower(limitParam) {
	case "", "default":
		limitGB = MaxStorageBytes / (1024 * 1024 * 1024)
	case "unlimited", "-1":
		limitGB = -1
	default:
		val, err := strconv.ParseInt(limitParam, 10, 64)
		if err != nil || val <= 0 {
			http.Error(w, "Invalid storage limit value", http.StatusBadRequest)
			return
		}
		limitGB = val
	}

	// Parse expiry
	var validUntil time.Time
	var expiryLabel string
	switch strings.ToLower(expiryParam) {
	case "1min":
		validUntil = time.Now().Add(time.Minute)
		expiryLabel = "1 Minute"
	case "6month":
		validUntil = time.Now().AddDate(0, 6, 0)
		expiryLabel = "6 Months"
	case "12month", "", "1year":
		validUntil = time.Now().AddDate(1, 0, 0)
		expiryLabel = "12 Months"
	case "lifetime", "99year":
		validUntil = time.Now().AddDate(99, 0, 0)
		expiryLabel = "Lifetime"
	default:
		http.Error(w, "Invalid expiry type", http.StatusBadRequest)
		return
	}

	// Build license object
	license := StorageLicense{
		LimitGB:     limitGB,
		IssuedAt:    time.Now(),
		ExpiryTypes: expiryLabel,
		ValidUntil:  validUntil,
		IsActivated: false,
		Company:     "Dogohube Systems Pvt. Ltd.",
		LicenseID:   fmt.Sprintf("LIC-%d", time.Now().Unix()),
		Version:     "v1.0.0",
	}

	// Generate signature
	license.Signature = generateSignature(license)

	// Mark license as "unused" (false)
	db[license.LicenseID] = false
	saveLicenseDB(db)

	// Encrypt license
	encrypted, err := encryptData(mustJSON(license))
	if err != nil {
		http.Error(w, "Failed to encrypt license data", http.StatusInternalServerError)
		return
	}

	// Send file
	filename := fmt.Sprintf("license_%s.key", strings.ReplaceAll(expiryLabel, " ", "_"))
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	w.Header().Set("Content-Type", "application/octet-stream")
	w.WriteHeader(http.StatusOK)
	w.Write(encrypted)

	fmt.Printf("[License] Issued %s (Limit: %d GB, Expiry: %s)\n",
		license.LicenseID, license.LimitGB, license.ExpiryTypes)
}

// helper: must marshal JSON, panic on error (simplifies)
func mustJSON(v interface{}) []byte {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		panic(err)
	}
	return data
}

func ActivateStorageLicense(w http.ResponseWriter, r *http.Request) {
	if err := EnsureLicenseDir(); err != nil {
		http.Error(w, "Failed to create license directory", http.StatusInternalServerError)
		return
	}

	file, _, err := r.FormFile("license")
	if err != nil {
		http.Error(w, "License file required", http.StatusBadRequest)
		return
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, "Cannot read license file", http.StatusInternalServerError)
		return
	}

	decrypted, err := decryptData(data)
	if err != nil {
		http.Error(w, "Invalid or corrupted license file", http.StatusBadRequest)
		return
	}

	var license StorageLicense
	if err := json.Unmarshal(decrypted, &license); err != nil {
		http.Error(w, "Invalid license format", http.StatusBadRequest)
		return
	}

	if !verifySignature(license) {
		http.Error(w, "License verification failed", http.StatusUnauthorized)
		return
	}

	if time.Now().After(license.ValidUntil) {
		http.Error(w, "License expired", http.StatusForbidden)
		return
	}

	license.IsActivated = true
	if err := saveEncryptedLicense(license); err != nil {
		http.Error(w, "Failed to activate license", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"success": true, "message": "Storage license activated successfully"}`))
}

// Initialize default license
func InitializeDefaultStorageLimit() error {
	if _, err := os.Stat(LicenseMetaFile); err == nil {
		existing, err := readEncryptedLicense()
		if err == nil && verifySignature(*existing) {
			return nil
		}
		fmt.Println("[WARN] Existing license invalid, regenerating...")
	}

	log.Println("MAX_STORAGE_BYTES:", os.Getenv("MAX_STORAGE_BYTES"))
	log.Println("MaxStorageBytes:", MaxStorageBytes)

	if err := EnsureLicenseDir(); err != nil {
		return err
	}

	// Create a 15 GB lifetime license (no expiry)
	lifetimeLicense := StorageLicense{
		LicenseID:   fmt.Sprintf("LIC-LIFE-%d", time.Now().Unix()),
		Company:     "Dogohube Systems Pvt. Ltd.",
		Version:     "v1.0.0",
		LimitGB:     MaxStorageBytes / (1024 * 1024 * 1024),
		IssuedAt:    time.Now(),
		ExpiryTypes: "Lifetime", // No expiry date
		IsActivated: true,
	}

	// Generate signature
	lifetimeLicense.Signature = generateSignature(lifetimeLicense)

	// Save encrypted license
	if err := saveEncryptedLicense(lifetimeLicense); err != nil {
		return fmt.Errorf("failed to save 15GB lifetime license: %v", err)
	}

	fmt.Println("[License] 15GB Lifetime License initialized successfully.")
	fmt.Printf("LicenseID: %s | Type: %s | Limit: %d GB\n",
		lifetimeLicense.LicenseID, lifetimeLicense.ExpiryTypes, lifetimeLicense.LimitGB)

	return nil
}

// ----------------- Usage Check -----------------

func ReadActiveLicense() (*StorageLicense, error) {
	license, err := readEncryptedLicense()
	if err != nil {
		return nil, errors.New("cannot read license: " + err.Error())
	}

	if !verifySignature(*license) {
		return nil, errors.New("license signature invalid")
	}

	if !license.IsActivated {
		return nil, errors.New("license not activated")
	}

	return license, nil
}

func GetCurrentStorageUsage(storagePath string) int64 {
	var total int64
	filepath.Walk(storagePath, func(_ string, info os.FileInfo, err error) error {
		if err == nil && !info.IsDir() {
			total += info.Size()
		}
		return nil
	})
	return total
}

func CheckStorageLimit(newBytes int64, storagePath string) error {
	license, err := ReadActiveLicense()
	if err != nil {
		return err
	}

	// Skip expiry check for lifetime licenses
	if license.ExpiryTypes != "Lifetime" && time.Now().After(license.ValidUntil) {
		return fmt.Errorf("license expired on %s", license.ValidUntil.Format(time.RFC3339))
	}

	// Unlimited storage (-1 = unlimited)
	if license.LimitGB < 0 {
		return nil
	}

	// Calculate current usage
	currentUsage := GetCurrentStorageUsage(storagePath)
	limitBytes := license.LimitGB * 1024 * 1024 * 1024

	if currentUsage+newBytes > limitBytes {
		return fmt.Errorf(
			"storage limit exceeded: current usage %s, limit %s",
			formatBytes(currentUsage),
			formatBytes(limitBytes),
		)
	}

	return nil
}

func formatBytes(b int64) string {
	const unit = 1024
	if b < unit {
		return fmt.Sprintf("%d B", b)
	}
	div, exp := int64(unit), 0
	for n := b / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(b)/float64(div), "KMGTPE"[exp])
}

// ListLicenses reads all license files in LicenseRootDir and returns their details
func ListLicenses() ([]StorageLicense, error) {
	var licenses []StorageLicense

	// Walk the license directory
	err := filepath.Walk(LicenseRootDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Only consider files ending with ".key" or ".meta"
		if !info.IsDir() && (strings.HasSuffix(info.Name(), ".key") || strings.HasSuffix(info.Name(), ".meta")) {
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}

			decrypted, err := decryptData(data)
			if err != nil {
				fmt.Printf("[WARN] Failed to decrypt %s: %v\n", info.Name(), err)
				return nil // skip invalid licenses
			}

			var license StorageLicense
			if err := json.Unmarshal(decrypted, &license); err != nil {
				fmt.Printf("[WARN] Invalid license JSON %s: %v\n", info.Name(), err)
				return nil
			}

			licenses = append(licenses, license)
		}
		return nil
	})

	if err != nil {
		return nil, err
	}

	return licenses, nil
}

func ListLicensesHandler(w http.ResponseWriter, r *http.Request) {
	licenses, err := ListLicenses()
	if err != nil {
		http.Error(w, "Failed to list licenses: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(licenses)
}
