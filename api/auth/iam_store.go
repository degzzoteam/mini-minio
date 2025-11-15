package auth

import (
	"bytes"
	"encoding/gob"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

const (
	// mybucketDir  = "config.sys/mybucket"
	IAMRootDir   = "config.sys/iam"
	UserMetaFile = IAMRootDir + "/xl.meta"
	PolicyDir    = IAMRootDir + "/policies"
)

// ---------- TYPES ----------

type Credentials struct {
	AccessKey      string   `json:"accessKey"`
	SecretKey      string   `json:"secretKey"`
	AllowedBuckets []string `json:"allowedBuckets,omitempty"`
}

// ----------------- FILE HELPERS -----------------
func EnsureIAMDirs() error {
	for _, d := range []string{IAMRootDir, PolicyDir} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			return err
		}
	}
	return nil
}

// ---------- USER MANAGEMENT ----------

// SaveAllUsers saves the map of users to xl.meta
func SaveAllUsers(users map[string]Identity) error {
	var buf bytes.Buffer
	enc := gob.NewEncoder(&buf)
	if err := enc.Encode(users); err != nil {
		return err
	}
	return os.WriteFile(UserMetaFile, buf.Bytes(), 0o600)
}

// LoadAllUsers loads all users from xl.meta
func LoadAllUsers() (map[string]Identity, error) {
	users := make(map[string]Identity)
	data, err := os.ReadFile(UserMetaFile)
	if err != nil {
		return users, err
	}
	if len(data) == 0 {
		return users, nil
	}
	dec := gob.NewDecoder(bytes.NewReader(data))
	if err := dec.Decode(&users); err != nil {
		return nil, err
	}
	return users, nil
}

// LoadUser loads a single user by username
func LoadUser(username string) (*Identity, error) {
	users, err := LoadAllUsers()
	if err != nil {
		return nil, err
	}
	user, ok := users[username]
	if !ok {
		return nil, errors.New("user not found")
	}
	return &user, nil
}
func ListUsers() ([]string, error) {
	users, err := LoadAllUsers()
	if err != nil {
		return nil, err
	}
	var list []string
	for k := range users {
		list = append(list, k)
	}
	return list, nil
}

// FindUserByKeys finds a user by their AccessKey and SecretKey
func FindUserByKeys(ak, sk string) (*Identity, error) {
	users, err := LoadAllUsers()
	println("users", users)
	if err != nil {
		return nil, err
	}

	for _, u := range users {
		if u.Credentials.AccessKey == ak && u.Credentials.SecretKey == sk {
			return &u, nil
		}
	}

	return nil, errors.New("invalid access key or secret key")
}

// ---------- DEFAULT ADMIN ----------
// ----------------- DEFAULT ADMIN -----------------
func InitializeDefaultAdmin() error {
	if _, err := os.Stat(UserMetaFile); err == nil {
		return nil // already exists
	}

	adminUser := os.Getenv("ADMIN_USER")
	adminPass := os.Getenv("ADMIN_PASS")
	if adminUser == "" {
		adminUser = "minioadmin"
	}
	if adminPass == "" {
		adminPass = "minioadmin"
	}

	fmt.Printf("Creating default admin: %s / %s\n", adminUser, adminPass)

	admin := Identity{
		Username:  adminUser,
		Password:  adminPass,
		Email:     "adhihari699@gmail.com",
		IsAdmin:   true,
		CreatedAt: time.Now(),
		Credentials: Credentials{
			AccessKey: adminUser,
			SecretKey: adminPass,
		},
		OrphanInterval: 0,
	}

	return SaveUser(admin)
}

// SaveUser adds or updates a single user
func SaveUser(user Identity) error {
	if err := EnsureIAMDirs(); err != nil {
		return err
	}
	users, _ := LoadAllUsers()
	users[user.Username] = user
	return SaveAllUsers(users)
}

func SaveUpdateUser(user Identity, oldUsername ...string) error {
	if err := EnsureIAMDirs(); err != nil {
		return err
	}
	users, _ := LoadAllUsers()

	// Remove old username if passed
	if len(oldUsername) > 0 && oldUsername[0] != "" && oldUsername[0] != user.Username {
		delete(users, oldUsername[0])
	}

	users[user.Username] = user
	return SaveAllUsers(users)
}

// ---------- POLICY HELPERS ----------

func SavePolicy(name string, policy Policy) error {
	path := filepath.Join(PolicyDir, name+".meta")
	data, _ := json.MarshalIndent(policy, "", "  ")
	return os.WriteFile(path, data, 0o600)
}

func LoadPolicy(name string) (*Policy, error) {
	path := filepath.Join(PolicyDir, name+".meta")
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var p Policy
	_ = json.Unmarshal(data, &p)
	return &p, nil
}

func ListPolicies() ([]string, error) {
	files, err := os.ReadDir(PolicyDir)
	if err != nil {
		return nil, err
	}
	var list []string
	for _, f := range files {
		list = append(list, f.Name())
	}
	return list, nil
}

type UpdateOrphanIntervalRequest struct {
	Username       string `json:"username"`
	OrphanInterval int    `json:"orphan_interval"` // in seconds, 0 = off
}

func UpdateOrphanIntervalHandler(w http.ResponseWriter, r *http.Request) {
	var req UpdateOrphanIntervalRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	// Load the user
	user, err := LoadUser(req.Username)
	if err != nil {
		http.Error(w, "user not found", http.StatusNotFound)
		return
	}

	// Update the interval
	user.OrphanInterval = req.OrphanInterval
	user.UpdatedAt = time.Now()

	// Save updated user
	if err := SaveUpdateUser(*user); err != nil {
		http.Error(w, "failed to update user", http.StatusInternalServerError)
		return
	}

	resp := map[string]interface{}{
		"success": true,
		"message": fmt.Sprintf("OrphanInterval updated to %d seconds for user %s", req.OrphanInterval, req.Username),
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}
