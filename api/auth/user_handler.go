package auth

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"sync"
	"time"
)

// CreateUserHandler creates a new user with auto-generated AK/SK and returns JSON
func CreateUserHandler(w http.ResponseWriter, r *http.Request) {
	username := r.URL.Query().Get("username")
	password := r.URL.Query().Get("password")
	isAdmin := r.URL.Query().Get("isAdmin") == "true" // optional: pass true/false

	if username == "" || password == "" {
		JsonResponse(w, map[string]interface{}{
			"success": false,
			"message": "username and password are required",
		})
		return
	}

	// Check if user already exists
	if _, err := LoadUser(username); err == nil {
		JsonResponse(w, map[string]interface{}{
			"success": false,
			"message": fmt.Sprintf("user '%s' already exists", username),
		})
		return
	}
	if _, err := LoadUser(username); err == nil {
		JsonResponse(w, map[string]interface{}{
			"success": false,
			"message": fmt.Sprintf("user '%s' already exists", username),
		})
		return
	}

	// Generate AK/SK
	ak, sk, err := GenerateKeys()
	if err != nil {
		JsonResponse(w, map[string]interface{}{
			"success": false,
			"message": fmt.Sprintf("failed to generate keys: %v", err),
		})
		return
	}

	// Create user struct
	user := Identity{
		Username:  username,
		Password:  password,
		IsAdmin:   isAdmin,
		CreatedAt: time.Now(),
		Credentials: Credentials{
			AccessKey: ak,
			SecretKey: sk,
		},
		ExtraKeys: []Credentials{},
	}

	// Save user
	if err := SaveUser(user); err != nil {
		JsonResponse(w, map[string]interface{}{
			"success": false,
			"message": fmt.Sprintf("failed to save user: %v", err),
		})
		return
	}

	// Return JSON response
	JsonResponse(w, map[string]interface{}{
		"success":   true,
		"message":   "User created successfully",
		"username":  user.Username,
		"accessKey": user.Credentials.AccessKey,
		"secretKey": user.Credentials.SecretKey,
		"isAdmin":   user.IsAdmin,
	})
}

// ==========================
// INISTAL UPDATE USER HANDLER
// ==========================

type UpdateUserRequest struct {
	Username    string `json:"username"`     // current username
	OldPassword string `json:"old_password"` // current password for verification
	NewUsername string `json:"new_username"` // new username
	NewPassword string `json:"new_password"` // new password
	Email       string `json:"Email"`        // Email
	Companyname string `json:"Companyname"`  // Companyname
}

type PendingUpdate struct {
	Username    string
	NewUsername string
	NewPassword string
	Email       string
	Companyname string
	AccessKey   string
	SecretKey   string
	ExpiresAt   time.Time
}

var pendingUpdates = make(map[string]PendingUpdate)
var updateMutex sync.Mutex

// -----------------------------
// STEP 1: REQUEST UPDATE - Send OTP
// -----------------------------
func RequestUserUpdateHandler(w http.ResponseWriter, r *http.Request) {
	var req UpdateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		JsonResponse(w, map[string]interface{}{"success": false, "message": "Invalid request"})
		return
	}

	if req.Username == "" || req.OldPassword == "" || req.NewUsername == "" || req.NewPassword == "" {
		JsonResponse(w, map[string]interface{}{"success": false, "message": "Missing fields"})
		return
	}

	user, err := LoadUser(req.Username)
	if err != nil {
		JsonResponse(w, map[string]interface{}{"success": false, "message": "User not found"})
		return
	}

	if user.Password != req.OldPassword {
		JsonResponse(w, map[string]interface{}{"success": false, "message": "Old password is incorrect"})
		return
	}

	// Generate OTP and store pending update
	otp := GenerateOTP()
	SaveOTP(user.Username, otp)

	// Generate new keys early
	ak, sk, err := GenerateKeys()
	if err != nil {
		JsonResponse(w, map[string]interface{}{"success": false, "message": "Failed to generate keys"})
		return
	}

	updateMutex.Lock()
	pendingUpdates[user.Username] = PendingUpdate{
		Username:    user.Username,
		NewUsername: req.NewUsername,
		NewPassword: req.NewPassword,
		Email:       req.Email,
		Companyname: req.Companyname,
		AccessKey:   ak,
		SecretKey:   sk,
		ExpiresAt:   time.Now().Add(10 * time.Minute),
	}
	updateMutex.Unlock()

	// Send OTP to new email
	err = SendEmail(req.Email, "Verify your account update", "Your OTP for account update is: "+otp)
	if err != nil {
		JsonResponse(w, map[string]interface{}{"success": false, "message": "Failed to send email"})
		return
	}

	JsonResponse(w, map[string]interface{}{
		"success": true,
		"message": "OTP sent to your new email. Please verify to apply changes.",
	})
}

type VerifyUserUpdateRequest struct {
	Username string `json:"username"`
	OTP      string `json:"otp"`
}

// -----------------------------
// STEP 2: VERIFY UPDATE - Apply after OTP verification
// -----------------------------
func VerifyUserUpdateHandler(w http.ResponseWriter, r *http.Request) {
	var req VerifyUserUpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		JsonResponse(w, map[string]interface{}{"success": false, "message": "Invalid request"})
		return
	}

	if req.Username == "" || req.OTP == "" {
		JsonResponse(w, map[string]interface{}{"success": false, "message": "Missing username or OTP"})
		return
	}

	if err := VerifyOTP(req.Username, req.OTP); err != nil {
		JsonResponse(w, map[string]interface{}{"success": false, "message": err.Error()})
		return
	}

	updateMutex.Lock()
	data, ok := pendingUpdates[req.Username]
	updateMutex.Unlock()

	if !ok || time.Now().After(data.ExpiresAt) {
		JsonResponse(w, map[string]interface{}{"success": false, "message": "Update session expired"})
		return
	}

	user, err := LoadUser(req.Username)
	if err != nil {
		JsonResponse(w, map[string]interface{}{"success": false, "message": "User not found"})
		return
	}

	// If username changed, delete old file
	if user.Username != data.NewUsername {
		oldUserPath := fmt.Sprintf("%s/%s.json", IAMRootDir, user.Username)
		_ = os.Remove(oldUserPath)
	}

	user.Username = data.NewUsername
	user.Password = data.NewPassword
	user.Email = data.Email
	user.Companyname = data.Companyname
	user.UpdatedAt = time.Now()
	user.Credentials = Credentials{
		AccessKey: data.AccessKey,
		SecretKey: data.SecretKey,
	}

	if err := SaveUpdateUser(*user, req.Username); err != nil {
		JsonResponse(w, map[string]interface{}{"success": false, "message": "Failed to save update"})
		return
	}

	// Clean up memory
	updateMutex.Lock()
	delete(pendingUpdates, req.Username)
	updateMutex.Unlock()

	JsonResponse(w, map[string]interface{}{
		"success":  true,
		"message":  "User updated and verified successfully",
		"username": user.Username,
	})
}

// ==========================
// DELETE USER HANDLER
// ==========================

type DeleteUserRequest struct {
	AdminUsername string `json:"adminUsername"`
	AdminPassword string `json:"adminPassword"`
	Username      string `json:"username"`
}

// DeleteUserHandler deletes a user after verifying credentials
func DeleteUserHandler(w http.ResponseWriter, r *http.Request) {
	var req DeleteUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		JsonResponse(w, map[string]interface{}{"error": "Invalid JSON body"})
		return
	}

	// Validate request body
	if req.AdminUsername == "" || req.AdminPassword == "" || req.Username == "" {
		JsonResponse(w, map[string]interface{}{"error": "adminUsername, adminPassword, and username are required"})
		return
	}

	// Load admin user
	admin, err := LoadUser(req.AdminUsername)
	if err != nil {
		JsonResponse(w, map[string]interface{}{"error": "Admin user not found"})
		return
	}

	// Verify admin credentials
	if !admin.IsAdmin || admin.Password != req.AdminPassword {
		JsonResponse(w, map[string]interface{}{"error": "Invalid admin credentials"})
		return
	}

	// Prevent admin from deleting themselves
	if req.AdminUsername == req.Username {
		JsonResponse(w, map[string]interface{}{"error": "Admin cannot delete their own account"})
		return
	}

	// Load all users
	users, err := LoadAllUsers()
	if err != nil {
		JsonResponse(w, map[string]interface{}{"error": "Failed to load users"})
		return
	}

	// Check if user exists
	if _, ok := users[req.Username]; !ok {
		JsonResponse(w, map[string]interface{}{"error": "User not found"})
		return
	}

	// Delete user from map
	delete(users, req.Username)

	// Save updated users
	if err := SaveAllUsers(users); err != nil {
		JsonResponse(w, map[string]interface{}{"error": "Failed to delete user"})
		return
	}

	JsonResponse(w, map[string]interface{}{
		"success": true,
		"user":    req.Username,
	})
}
