// package auth

// import (
// 	"encoding/json"
// 	"net/http"
// 	"time"

// 	"github.com/golang-jwt/jwt/v5"
// )

// // LoginReq is the request body
// type LoginReq struct {
// 	Username string `json:"username"`
// 	Password string `json:"password"`
// }

// // LoginResp is the response body
// type LoginResp struct {
// 	Token     string `json:"token"`
// 	Username  string `json:"username"`
// 	IsAdmin   bool   `json:"is_admin"`
// 	AccessKey string `json:"access_key"`
// 	SecretKey string `json:"secret_key"`
// }

// // LoginHandler authenticates a user and returns JWT + credentials
// // ----------------- LOGIN HANDLER -----------------
// func LoginHandler(w http.ResponseWriter, r *http.Request) {
// 	var body LoginReq
// 	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
// 		http.Error(w, "Invalid JSON body", http.StatusBadRequest)
// 		return
// 	}

// 	user, err := LoadUser(body.Username)
// 	if err != nil || user.Password != body.Password {
// 		http.Error(w, "Invalid username or password", http.StatusUnauthorized)
// 		return
// 	}

// 	// Generate JWT valid for 1 day
// 	exp := time.Now().Add(24 * time.Hour)
// 	// claims := jwt.MapClaims{
// 	// 	"username": user.Username,
// 	// 	"is_admin": user.IsAdmin,
// 	// 	"exp":      exp.Unix(),
// 	// }

// 	claims := jwt.MapClaims{
// 		"username":  user.Username, // keep username
// 		"accessKey": user.Credentials.AccessKey,
// 		"secretKey": user.Credentials.SecretKey,
// 		"is_admin":  user.IsAdmin,
// 		"exp":       exp.Unix(),
// 	}
// 	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
// 	tokenString, err := token.SignedString(jwtSecret)

// 	if err != nil {
// 		http.Error(w, "Failed to generate token", http.StatusInternalServerError)
// 		return
// 	}
// 	resp := LoginResp{
// 		Token:     tokenString,
// 		Username:  user.Username,
// 		IsAdmin:   user.IsAdmin,
// 		AccessKey: user.Credentials.AccessKey,
// 		SecretKey: user.Credentials.SecretKey,
// 	}

// 	w.Header().Set("Content-Type", "application/json")
// 	json.NewEncoder(w).Encode(resp)
// }

package auth

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type LoginReq struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type LoginResp struct {
	Token     string `json:"token"`
	Username  string `json:"username"`
	IsAdmin   bool   `json:"is_admin"`
	AccessKey string `json:"access_key"`
	SecretKey string `json:"secret_key"`
	IP        string `json:"ip"`
	Location  string `json:"location"`
}

// Helper: get client IP safely (handles proxies and loopback)
func getClientIP(r *http.Request) string {
	xff := r.Header.Get("X-Forwarded-For")
	if xff != "" {
		ips := strings.Split(xff, ",")
		for _, ip := range ips {
			ip = strings.TrimSpace(ip)
			parsedIP := net.ParseIP(ip)
			if parsedIP != nil && !parsedIP.IsLoopback() {
				return ip
			}
		}
	}
	ip, _, _ := net.SplitHostPort(r.RemoteAddr)
	return ip
}

// Helper: detect if IP is private (LAN / localhost)
func isPrivateIP(ip string) bool {
	parsedIP := net.ParseIP(ip)
	privateRanges := []string{
		"10.", "172.16.", "172.17.", "172.18.", "172.19.", "172.20.",
		"172.21.", "172.22.", "172.23.", "172.24.", "172.25.", "172.26.",
		"172.27.", "172.28.", "172.29.", "172.30.", "172.31.", "192.168.",
		"127.", "::1",
	}
	if parsedIP == nil {
		return false
	}
	for _, prefix := range privateRanges {
		if strings.HasPrefix(ip, prefix) {
			return true
		}
	}
	return false
}

// Helper: get location from IP using free API
func getLocationFromIP(ip string) string {
	// Handle private/local IPs without external lookup
	if isPrivateIP(ip) {
		return "Private Network / Localhost"
	}

	url := fmt.Sprintf("http://ip-api.com/json/%s", ip)
	resp, err := http.Get(url)
	if err != nil {
		return "Unknown"
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "Unknown"
	}

	var data struct {
		Status  string `json:"status"`
		Country string `json:"country"`
		Region  string `json:"regionName"`
		City    string `json:"city"`
	}

	if err := json.Unmarshal(body, &data); err != nil {
		return "Unknown"
	}

	// Handle failed or empty responses
	if data.Status == "fail" || (data.City == "" && data.Region == "" && data.Country == "") {
		return "Private Network / Localhost"
	}

	return fmt.Sprintf("%s, %s, %s", data.City, data.Region, data.Country)
}

// LoginHandler authenticates user and generates JWT
// func LoginHandler(w http.ResponseWriter, r *http.Request) {
// 	var body LoginReq
// 	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
// 		http.Error(w, "Invalid JSON body", http.StatusBadRequest)
// 		return
// 	}

// 	user, err := LoadUser(body.Username)
// 	if err != nil || user.Password != body.Password {
// 		http.Error(w, "Invalid username or password", http.StatusUnauthorized)
// 		return
// 	}

// 	// Create JWT token
// 	exp := time.Now().Add(24 * time.Hour)
// 	claims := jwt.MapClaims{
// 		"username":  user.Username,
// 		"accessKey": user.Credentials.AccessKey,
// 		"secretKey": user.Credentials.SecretKey,
// 		"is_admin":  user.IsAdmin,
// 		"exp":       exp.Unix(),
// 	}

// 	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
// 	tokenString, err := token.SignedString(jwtSecret)
// 	if err != nil {
// 		http.Error(w, "Failed to generate token", http.StatusInternalServerError)
// 		return
// 	}

// 	// Get IP and location
// 	ip := getClientIP(r)
// 	location := getLocationFromIP(ip)

// 	// Save login event
// 	SaveLog(LogEvent{
// 		Time:    time.Now(),
// 		Action:  "login",
// 		Bucket:  ip,
// 		Object:  location,
// 		Status:  "success",
// 		Message: "login successfully",
// 	})

// 	// Send response
// 	resp := LoginResp{
// 		Token:     tokenString,
// 		Username:  user.Username,
// 		IsAdmin:   user.IsAdmin,
// 		AccessKey: user.Credentials.AccessKey,
// 		SecretKey: user.Credentials.SecretKey,
// 		IP:        ip,
// 		Location:  location,
// 	}

//		w.Header().Set("Content-Type", "application/json")
//		json.NewEncoder(w).Encode(resp)
//	}
//
// LoginHandler authenticates user by username or email and generates JWT
func LoginHandler(w http.ResponseWriter, r *http.Request) {
	var body LoginReq
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "Invalid JSON body", http.StatusBadRequest)
		return
	}

	input := strings.TrimSpace(body.Username)
	users, err := LoadAllUsers()
	if err != nil {
		http.Error(w, "Failed to load users", http.StatusInternalServerError)
		return
	}

	var user *Identity
	for _, u := range users {
		if strings.EqualFold(u.Username, input) || strings.EqualFold(u.Email, input) {
			user = &u
			break
		}
	}

	if user == nil || user.Password != body.Password {
		http.Error(w, "Invalid username/email or password", http.StatusUnauthorized)
		return
	}

	// Create JWT token
	exp := time.Now().Add(24 * time.Hour)
	claims := jwt.MapClaims{
		"username":  user.Username,
		"accessKey": user.Credentials.AccessKey,
		"secretKey": user.Credentials.SecretKey,
		"is_admin":  user.IsAdmin,
		"exp":       exp.Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(jwtSecret)
	if err != nil {
		http.Error(w, "Failed to generate token", http.StatusInternalServerError)
		return
	}

	// Get IP and location
	ip := getClientIP(r)
	location := getLocationFromIP(ip)

	// Save login event
	SaveLog(LogEvent{
		Time:    time.Now(),
		Action:  "login",
		Bucket:  ip,
		Object:  location,
		Status:  "success",
		Message: "login successfully",
	})

	// Send response
	resp := LoginResp{
		Token:     tokenString,
		Username:  user.Username,
		IsAdmin:   user.IsAdmin,
		AccessKey: user.Credentials.AccessKey,
		SecretKey: user.Credentials.SecretKey,
		IP:        ip,
		Location:  location,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

type VerifyPasswordReq struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type VerifyPasswordResp struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Token   string `json:"token,omitempty"`
}

type User struct {
	Username string
	Password string
	IsAdmin  bool
}

// ✅ Simplified Verify Password Handler
func VerifyPasswordHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var body VerifyPasswordReq
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	user, err := LoadUser(body.Username)
	if err != nil {
		json.NewEncoder(w).Encode(VerifyPasswordResp{
			Success: false,
			Message: "User not found",
		})
		return
	}

	if user.Password != body.Password {
		json.NewEncoder(w).Encode(VerifyPasswordResp{
			Success: false,
			Message: "Incorrect password",
		})
		return
	}

	// Generate token valid for 1 hour
	exp := time.Now().Add(1 * time.Hour)
	claims := jwt.MapClaims{
		"username": user.Username,
		"is_admin": user.IsAdmin,
		"exp":      exp.Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(jwtSecret)
	if err != nil {
		http.Error(w, "Failed to generate token", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(VerifyPasswordResp{
		Success: true,
		Message: "Password verified successfully",
		Token:   tokenString,
	})
}
