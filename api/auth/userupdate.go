// package auth

// import (
// 	"encoding/json"
// 	"errors"
// 	"fmt"
// 	"math/rand"
// 	"net/http"
// 	"net/smtp"
// 	"os"
// 	"time"
// )

// type OTPData struct {
// 	OTP       string    `json:"otp"`
// 	ExpiresAt time.Time `json:"expires_at"`
// }

// const OTPFile = IAMRootDir + "/otp.tmp"

// func GenerateOTP() string {
// 	rand.Seed(time.Now().UnixNano())
// 	return fmt.Sprintf("%06d", rand.Intn(1000000)) // 6-digit OTP
// }

// func SaveOTP(otp string) error {
// 	data := OTPData{
// 		OTP:       otp,
// 		ExpiresAt: time.Now().Add(10 * time.Minute),
// 	}
// 	buf, _ := json.Marshal(data)
// 	return os.WriteFile(OTPFile, buf, 0o600)
// }

// func VerifyOTP(input string) error {
// 	buf, err := os.ReadFile(OTPFile)
// 	if err != nil {
// 		return errors.New("OTP not found")
// 	}
// 	var data OTPData
// 	_ = json.Unmarshal(buf, &data)

// 	if time.Now().After(data.ExpiresAt) {
// 		return errors.New("OTP expired")
// 	}
// 	if data.OTP != input {
// 		return errors.New("invalid OTP")
// 	}

// 	// OTP is valid, remove file
// 	_ = os.Remove(OTPFile)
// 	return nil
// }

// func SendEmail(to, subject, body string) error {
// 	from := "degzzoteam@gmail.com"
// 	password := "pftw mrni kuqm bxzw" // Gmail app password

// 	msg := "From: " + from + "\n" +
// 		"To: " + to + "\n" +
// 		"Subject: " + subject + "\n\n" +
// 		body

// 	return smtp.SendMail(
// 		"smtp.gmail.com:587",
// 		smtp.PlainAuth("", from, password, "smtp.gmail.com"),
// 		from,
// 		[]string{to},
// 		[]byte(msg),
// 	)
// }

// type ForgotPasswordRequest struct {
// 	Username string `json:"username"`
// }

// func ForgotPasswordHandler(w http.ResponseWriter, r *http.Request) {
// 	var req ForgotPasswordRequest
// 	_ = json.NewDecoder(r.Body).Decode(&req)

// 	user, err := LoadUser(req.Username)
// 	if err != nil {
// 		JsonResponse(w, map[string]interface{}{"success": false, "message": "user not found"})
// 		return
// 	}
// 	println(user.Email)
// 	otp := GenerateOTP()
// 	_ = SaveOTP(otp)
// 	err = SendEmail(user.Email, "Your OTP for password reset", "OTP: "+otp+user.Username)
// 	if err != nil {
// 		fmt.Println("Failed to send email:", err)
// 		JsonResponse(w, map[string]interface{}{
// 			"success": false,
// 			"message": fmt.Sprintf("Failed to send email: %v", err),
// 		})
// 		return
// 	}

// 	JsonResponse(w, map[string]interface{}{"success": true, "message": "OTP sent to your email"})
// }

// type ResetPasswordRequest struct {
// 	Username    string `json:"username"`
// 	OTP         string `json:"otp"`
// 	NewPassword string `json:"new_password"`
// }

// func ResetPasswordHandler(w http.ResponseWriter, r *http.Request) {
// 	var req ResetPasswordRequest
// 	_ = json.NewDecoder(r.Body).Decode(&req)

// 	// Verify OTP
// 	if err := VerifyOTP(req.OTP); err != nil {
// 		JsonResponse(w, map[string]interface{}{"success": false, "message": err.Error()})
// 		return
// 	}

// 	// Load user
// 	user, err := LoadUser(req.Username)
// 	if err != nil {
// 		JsonResponse(w, map[string]interface{}{"success": false, "message": "user not found"})
// 		return
// 	}

// 	// Update password
// 	user.Password = req.NewPassword
// 	user.UpdatedAt = time.Now()
// 	_ = SaveUpdateUser(*user)

// 	JsonResponse(w, map[string]interface{}{"success": true, "message": "Password updated successfully"})
// }

package auth

import (
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"net/http"
	"net/smtp"
	"strings"
	"sync"
	"time"
)

// -----------------------------
// Structures for OTP Handling
// -----------------------------

type ForgotPasswordRequest struct {
	Username string `json:"username"` // username or email
}

type ResetPasswordRequest struct {
	Username    string `json:"username"`
	OTP         string `json:"otp"`
	NewPassword string `json:"new_password"`
	NewUsername string `json:"new_"`
}

type OTPData struct {
	OTP       string
	ExpiresAt time.Time
}

var (
	otpStore = make(map[string]OTPData)
	otpMutex sync.Mutex
)

// LoadUserByEmail loads a user by their registered email address
func LoadUserByEmail(email string) (*Identity, error) {
	allIdentities, err := LoadAllUsers()
	if err != nil {
		return nil, err
	}

	for _, u := range allIdentities {
		if strings.EqualFold(u.Email, email) {
			return &u, nil
		}
	}

	return nil, fmt.Errorf("user with email %s not found", email)
}

// -----------------------------
// OTP Handling Functions
// -----------------------------

func GenerateOTP() string {
	rand.Seed(time.Now().UnixNano())
	return fmt.Sprintf("%06d", rand.Intn(1000000))
}

func SaveOTP(username, otp string) {
	otpMutex.Lock()
	defer otpMutex.Unlock()

	otpStore[username] = OTPData{
		OTP:       otp,
		ExpiresAt: time.Now().Add(5 * time.Minute),
	}
}

func VerifyOTP(username, inputOTP string) error {
	otpMutex.Lock()
	defer otpMutex.Unlock()

	data, ok := otpStore[username]
	if !ok {
		return errors.New("OTP not found or expired")
	}

	if time.Now().After(data.ExpiresAt) {
		delete(otpStore, username)
		return errors.New("OTP expired")
	}

	if data.OTP != inputOTP {
		return errors.New("invalid OTP")
	}

	delete(otpStore, username)
	return nil
}

// -----------------------------
// Email Sender
// -----------------------------

func SendEmail(to, subject, body string) error {
	from := "degzzoteam@gmail.com"
	password := "wxon jrcn tynk aiiv" // ⚠️ Use your real Gmail App Password (no spaces)

	msg := "From: " + from + "\n" +
		"To: " + to + "\n" +
		"Subject: " + subject + "\n\n" +
		body

	return smtp.SendMail(
		"smtp.gmail.com:587",
		smtp.PlainAuth("", from, password, "smtp.gmail.com"),
		from,
		[]string{to},
		[]byte(msg),
	)
}

// -----------------------------
// Forgot Password Handler
// -----------------------------

func ForgotPasswordHandler(w http.ResponseWriter, r *http.Request) {
	var req ForgotPasswordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		JsonResponse(w, map[string]interface{}{"success": false, "message": "Invalid request"})
		return
	}

	input := strings.TrimSpace(req.Username)
	var user *Identity
	var err error

	// Decide if input is email or username
	if strings.Contains(input, "@") {
		user, err = LoadUserByEmail(input)
	} else {
		user, err = LoadUser(input)
	}

	if err != nil || user == nil {
		JsonResponse(w, map[string]interface{}{
			"success": false,
			"message": "User not found",
		})
		return
	}

	// Generate and save OTP
	otp := GenerateOTP()
	SaveOTP(user.Username, otp)
	println("test userdata ", user.Username)
	fmt.Println("Sending OTP to:", user.Email)

	err = SendEmail(user.Email, "Your OTP for password reset", "Your OTP is: "+otp)
	if err != nil {
		fmt.Println("Failed to send email:", err)
		JsonResponse(w, map[string]interface{}{
			"success": false,
			"message": "Failed to send email",
		})
		return
	}

	JsonResponse(w, map[string]interface{}{
		"success":  true,
		"message":  "OTP sent to your registered email address",
		"username": user.Username,
	})
}

// -----------------------------
// Reset Password Handler
// -----------------------------

func ResetPasswordHandler(w http.ResponseWriter, r *http.Request) {
	var req ResetPasswordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		JsonResponse(w, map[string]interface{}{"success": false, "message": "Invalid request"})
		return
	}

	user, err := LoadUser(req.Username)
	if err != nil || user == nil {
		JsonResponse(w, map[string]interface{}{
			"success": false,
			"message": "User not found",
		})
		return
	}

	if err := VerifyOTP(user.Username, req.OTP); err != nil {
		JsonResponse(w, map[string]interface{}{"success": false, "message": err.Error()})
		return
	}

	user.Username = req.NewUsername
	user.Password = req.NewPassword
	user.UpdatedAt = time.Now()

	if err := SaveUpdateUser(*user); err != nil {
		JsonResponse(w, map[string]interface{}{"success": false, "message": "Failed to update password"})
		return
	}

	JsonResponse(w, map[string]interface{}{
		"success": true,
		"message": "Password updated successfully",
	})
}
