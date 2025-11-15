package auth

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	// "time"
)

// ----------------- Request / Response types -----------------

// AddKeyRequest is the JSON body for creating a new extra key
type AddKeyRequest struct {
	Username string   `json:"username"`
	Buckets  []string `json:"buckets"`
}

// KeyResponse is used for single-key responses
type KeyResponse struct {
	Success   bool   `json:"success"`
	Message   string `json:"message"`
	AccessKey string `json:"accessKey,omitempty"`
	SecretKey string `json:"secretKey,omitempty"`
}

// KeyListResponse is used for listing / deletion responses
type KeyListResponse struct {
	Success bool          `json:"success"`
	Message string        `json:"message"`
	Keys    []Credentials `json:"keys,omitempty"`
}

// ----------------- Core: generate + save key with buckets -----------------

// AddGenerateKeys generates a new AK/SK for an existing user, attaches allowed buckets, saves the user
// NOTE: uses existing LoadUser and SaveUser functions present elsewhere in the package.
func AddGenerateKeys(username string, buckets []string) (*Credentials, error) {
	// Load user
	user, err := LoadUser(username)
	if err != nil {
		return nil, fmt.Errorf("user not found: %v", err)
	}

	// Generate new AK/SK (uses your existing GenerateKeys function)
	ak, sk, err := GenerateKeys()
	if err != nil {
		return nil, fmt.Errorf("failed to generate keys: %v", err)
	}

	newCred := Credentials{
		AccessKey:      ak,
		SecretKey:      sk,
		AllowedBuckets: buckets,
	}

	// Append the new credential to ExtraKeys
	user.ExtraKeys = append(user.ExtraKeys, newCred)

	// // update last modified/metadata if you have such fields (optional)
	// if user.UpdatedAt == nil {
	// 	now := time.Now()
	// 	user.UpdatedAt = &now
	// } else {
	// 	t := time.Now()
	// 	user.UpdatedAt = &t
	// }

	// Save updated user (uses SaveUser defined elsewhere)
	if err := SaveUser(*user); err != nil {
		return nil, fmt.Errorf("failed to save user: %v", err)
	}

	return &newCred, nil
}

// ----------------- HTTP Handlers -----------------

// AddAccessKeyHandler handles POST /add-key (JSON body: username + buckets)
func AddAccessKeyHandler(w http.ResponseWriter, r *http.Request) {
	var req AddKeyRequest

	// Parse JSON body
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(KeyResponse{Success: false, Message: "invalid JSON body"})
		return
	}

	// Validation
	if req.Username == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(KeyResponse{Success: false, Message: "username is required"})
		return
	}
	if len(req.Buckets) == 0 {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(KeyResponse{Success: false, Message: "at least one bucket is required"})
		return
	}

	// Verify that requested buckets exist on disk (storage root assumed ./storage)
	missingBuckets := []string{}
	for _, bucket := range req.Buckets {
		bucketPath := filepath.Join("./storage", bucket)
		if _, err := os.Stat(bucketPath); os.IsNotExist(err) {
			missingBuckets = append(missingBuckets, bucket)
		}
	}
	if len(missingBuckets) > 0 {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(KeyResponse{
			Success: false,
			Message: fmt.Sprintf("The following bucket(s) do not exist: %v", missingBuckets),
		})
		return
	}

	// Generate new access keys and attach allowed buckets
	cred, err := AddGenerateKeys(req.Username, req.Buckets)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(KeyResponse{Success: false, Message: err.Error()})
		return
	}

	// Optional: log assigned buckets for debugging
	for _, bucket := range req.Buckets {
		fmt.Printf("✅ Assigned bucket '%s' to key %s for user %s\n", bucket, cred.AccessKey, req.Username)
	}

	// Respond with key info (includes AllowedBuckets implicitly saved on the user)
	json.NewEncoder(w).Encode(KeyResponse{
		Success:   true,
		Message:   fmt.Sprintf("New key generated for %d bucket(s)", len(req.Buckets)),
		AccessKey: cred.AccessKey,
		SecretKey: cred.SecretKey,
	})
}

// ListKeysHandler returns only the extra/generated AK/SK pairs for a user
func ListKeysHandler(w http.ResponseWriter, r *http.Request) {
	username := r.URL.Query().Get("username")
	if username == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(KeyListResponse{
			Success: false,
			Message: "username is required",
		})
		return
	}

	user, err := LoadUser(username)
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(KeyListResponse{
			Success: false,
			Message: fmt.Sprintf("user not found: %v", err),
		})
		return
	}

	keys := user.ExtraKeys
	if len(keys) == 0 {
		json.NewEncoder(w).Encode(KeyListResponse{
			Success: true,
			Message: "No extra keys generated yet",
			Keys:    []Credentials{},
		})
		return
	}

	json.NewEncoder(w).Encode(KeyListResponse{
		Success: true,
		Message: "Extra keys fetched successfully",
		Keys:    keys,
	})
}

// DeleteKeyHandler removes an extra key from a user
func DeleteKeyHandler(w http.ResponseWriter, r *http.Request) {
	username := r.URL.Query().Get("username")
	accessKey := r.URL.Query().Get("accessKey")

	if username == "" || accessKey == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(KeyListResponse{
			Success: false,
			Message: "username and accessKey are required",
		})
		return
	}

	// Load user
	user, err := LoadUser(username)
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(KeyListResponse{
			Success: false,
			Message: fmt.Sprintf("user not found: %v", err),
		})
		return
	}

	// Find and delete the key from ExtraKeys
	found := false
	newKeys := []Credentials{}
	for _, k := range user.ExtraKeys {
		if k.AccessKey == accessKey {
			found = true
			continue // skip this key to delete
		}
		newKeys = append(newKeys, k)
	}

	if !found {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(KeyListResponse{
			Success: false,
			Message: "accessKey not found in user's extra keys",
		})
		return
	}

	user.ExtraKeys = newKeys

	// Save the updated user
	if err := SaveUser(*user); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(KeyListResponse{
			Success: false,
			Message: fmt.Sprintf("failed to save user: %v", err),
		})
		return
	}

	// Return success
	json.NewEncoder(w).Encode(KeyListResponse{
		Success: true,
		Message: "Key deleted successfully",
		Keys:    user.ExtraKeys,
	})
}
