// package auth

// import (
// 	"context"
// 	"errors"
// 	"fmt"
// 	"net/http"
// 	"os"
// 	"strings"
// 	"time"

// 	"github.com/golang-jwt/jwt/v5"
// )

// // JWT secret (can be changed)
// var jwtSecret = []byte(os.Getenv("AUTH_SECRET_KEY"))

// type contextKey string

// const userContextKey = contextKey("auth_user")

// // WithUserContext sets user info in request context
// func WithUserContext(ctx context.Context, user *Identity) context.Context {
// 	return context.WithValue(ctx, userContextKey, user)
// }

// // GetUserFromContext retrieves user info from context
// func GetUserFromContext(ctx context.Context) (*Identity, bool) {
// 	u, ok := ctx.Value(userContextKey).(*Identity)
// 	return u, ok
// }

// // AuthMiddleware authenticates requests using JWT or direct AK/SK headers
// func AuthMiddleware(next http.Handler) http.Handler {
// 	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

// 		var ak, sk string

// 		// 1. Try JWT Authorization first
// 		authHeader := r.Header.Get("Authorization")
// 		if strings.HasPrefix(authHeader, "Bearer ") {
// 			tokenString := strings.TrimPrefix(authHeader, "Bearer ")
// 			claims := jwt.MapClaims{}
// 			token, err := jwt.ParseWithClaims(tokenString, &claims, func(token *jwt.Token) (interface{}, error) {
// 				if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
// 					return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
// 				}
// 				return jwtSecret, nil
// 			})
// 			if err != nil || !token.Valid {
// 				JsonResponse(w, JsonDataResponse{Success: false, Message: "Invalid or expired token"})
// 				// http.Error(w, "Invalid or expired token", http.StatusUnauthorized)
// 				return
// 			}
// 			// Extract AK/SK from claims
// 			var ok bool
// 			ak, ok = claims["accessKey"].(string)
// 			if !ok {
// 				JsonResponse(w, JsonDataResponse{Success: false, Message: "Invalid token claims (accessKey missing)"})
// 				// http.Error(w, "Invalid token claims (accessKey missing)", http.StatusUnauthorized)
// 				return
// 			}
// 			sk, ok = claims["secretKey"].(string)
// 			if !ok {
// 				JsonResponse(w, JsonDataResponse{Success: false, Message: "Invalid token claims (accessKey missing)"})
// 				// http.Error(w, "Invalid token claims (secretKey missing)", http.StatusUnauthorized)
// 				return
// 			}

// 			// Optional: check expiration
// 			if exp, ok := claims["exp"].(float64); ok {
// 				if time.Unix(int64(exp), 0).Before(time.Now()) {
// 					JsonResponse(w, JsonDataResponse{Success: false, Message: "Token expired"})
// 					// http.Error(w, "Token expired", http.StatusUnauthorized)
// 					return
// 				}
// 			}

// 		} else {
// 			// 2. Fall back to direct headers
// 			ak = r.Header.Get("X-Amz-Access-Key")
// 			sk = r.Header.Get("X-Amz-Secret-Key")
// 			if ak == "" || sk == "" {
// 				JsonResponse(w, JsonDataResponse{Success: false, Message: "Missing access key or secret key"})
// 				// http.Error(w, "Missing access key or secret key", http.StatusUnauthorized)
// 				return
// 			}
// 		}

// 		// Verify keys against stored users
// 		ok, user, err := VerifyKeys(ak, sk)
// 		if err != nil {
// 			JsonResponse(w, JsonDataResponse{Success: false, Message: "Unauthorized: invalid / incorrect  access key or secret key"})
// 			// http.Error(w, "Unauthorized: invalid / incorrect  access key or secret key", http.StatusUnauthorized)
// 			return
// 		}
// 		if !ok {
// 			println(user, "user:")
// 			JsonResponse(w, JsonDataResponse{Success: false, Message: "Unauthorized: invalid access key or secret key"})
// 			// http.Error(w, "Unauthorized: invalid access key or secret key", http.StatusUnauthorized)
// 			return
// 		}

// 		// Inject user into request context
// 		ctx := WithUserContext(r.Context(), user)
// 		next.ServeHTTP(w, r.WithContext(ctx))
// 	})
// }

// // VerifyKeys checks if the provided AK/SK matches a user
// func VerifyKeys(ak, sk string) (bool, *Identity, error) {
// 	users, err := LoadAllUsers()
// 	if err != nil {
// 		return false, nil, err
// 	}

//		for _, u := range users {
//			if u.Credentials.AccessKey == ak && u.Credentials.SecretKey == sk {
//				// Avoid pointer to loop variable issue
//				userCopy := u
//				return true, &userCopy, nil
//			}
//		}
//		return false, nil, errors.New("invalid access key or secret key")
//	}

// package auth

// import (
// 	"context"
// 	"fmt"
// 	"net/http"
// 	"os"
// 	"strings"
// 	"time"

// 	"github.com/golang-jwt/jwt/v5"
// )

// // JWT secret (from .env)
// var jwtSecret = []byte(os.Getenv("AUTH_SECRET_KEY"))

// type contextKey string

// const (
// 	userContextKey    = contextKey("auth_user")
// 	allowedBucketsKey = contextKey("allowed_buckets")
// )

// // ----------------------
// // Context Helpers
// // ----------------------

// func WithUserContext(ctx context.Context, user *Identity) context.Context {
// 	return context.WithValue(ctx, userContextKey, user)
// }

// func GetUserFromContext(ctx context.Context) (*Identity, bool) {
// 	u, ok := ctx.Value(userContextKey).(*Identity)
// 	return u, ok
// }

// func WithAllowedBuckets(ctx context.Context, buckets []string) context.Context {
// 	return context.WithValue(ctx, allowedBucketsKey, buckets)
// }

// func GetAllowedBucketsFromContext(ctx context.Context) []string {
// 	if v := ctx.Value(allowedBucketsKey); v != nil {
// 		if b, ok := v.([]string); ok {
// 			return b
// 		}
// 	}
// 	return []string{}
// }

// // ----------------------
// // Main Auth Middleware
// // ----------------------

// func AuthMiddleware(next http.Handler) http.Handler {
// 	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
// 		var ak, sk string

// 		// 1️⃣ Try JWT (Bearer token)
// 		authHeader := r.Header.Get("Authorization")
// 		if strings.HasPrefix(authHeader, "Bearer ") {
// 			tokenString := strings.TrimPrefix(authHeader, "Bearer ")
// 			claims := jwt.MapClaims{}
// 			token, err := jwt.ParseWithClaims(tokenString, &claims, func(token *jwt.Token) (interface{}, error) {
// 				if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
// 					return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
// 				}
// 				return jwtSecret, nil
// 			})
// 			if err != nil || !token.Valid {
// 				JsonResponse(w, JsonDataResponse{Success: false, Message: "Invalid or expired token"})
// 				return
// 			}

// 			ak, _ = claims["accessKey"].(string)
// 			sk, _ = claims["secretKey"].(string)

// 			if ak == "" || sk == "" {
// 				JsonResponse(w, JsonDataResponse{Success: false, Message: "Invalid token claims"})
// 				return
// 			}

// 			if exp, ok := claims["exp"].(float64); ok && time.Unix(int64(exp), 0).Before(time.Now()) {
// 				JsonResponse(w, JsonDataResponse{Success: false, Message: "Token expired"})
// 				return
// 			}

// 		} else {
// 			// 2️⃣ Fallback: AK/SK headers
// 			ak = r.Header.Get("X-Amz-Access-Key")
// 			sk = r.Header.Get("X-Amz-Secret-Key")
// 			if ak == "" || sk == "" {
// 				JsonResponse(w, JsonDataResponse{Success: false, Message: "Missing access key or secret key"})
// 				return
// 			}
// 		}

// 		// 3️⃣ Verify keys
// 		ok, user, cred, err := VerifyKeys(ak, sk)
// 		if err != nil {
// 			JsonResponse(w, JsonDataResponse{Success: false, Message: "Internal error during authentication"})
// 			return
// 		}
// 		if !ok || user == nil || cred == nil {
// 			JsonResponse(w, JsonDataResponse{Success: false, Message: "Unauthorized"})
// 			return
// 		}

// 		// Debug info for development
// 		fmt.Println("✅ Authenticated user:", user.Username)
// 		fmt.Println("✅ Allowed Buckets:", cred.AllowedBuckets)

// 		// 4️⃣ Inject user + allowed buckets into context
// 		ctx := WithUserContext(r.Context(), user)
// 		ctx = WithAllowedBuckets(ctx, cred.AllowedBuckets)
// 		next.ServeHTTP(w, r.WithContext(ctx))
// 	})
// }

// // ----------------------
// // VerifyKeys function
// // ----------------------

// func VerifyKeys(ak, sk string) (bool, *Identity, *Credentials, error) {
// 	users, err := LoadAllUsers()
// 	if err != nil {
// 		return false, nil, nil, err
// 	}

// 	for _, user := range users {
// 		// ✅ Check main key
// 		if user.Credentials.AccessKey == ak && user.Credentials.SecretKey == sk {
// 			return true, &user, &user.Credentials, nil
// 		}

// 		// ✅ Check extra keys
// 		for _, extra := range user.ExtraKeys {
// 			if extra.AccessKey == ak && extra.SecretKey == sk {
// 				// If extra key doesn't explicitly have AllowedBuckets,
// 				// fallback to user’s global bucket permissions (optional)
// 				if len(extra.AllowedBuckets) == 0 && len(user.Credentials.AllowedBuckets) > 0 {
// 					extra.AllowedBuckets = user.Credentials.AllowedBuckets
// 				}
// 				return true, &user, &extra, nil
// 			}
// 		}
// 	}

// 	return false, nil, nil, nil
// }

// // ----------------------
// // Bucket Permission Checker
// // ----------------------

//	func CheckBucketPermission(r *http.Request, bucket string) bool {
//		if bucket == "" {
//			return false
//		}
//		allowed := GetAllowedBucketsFromContext(r.Context())
//		for _, b := range allowed {
//			if b == bucket {
//				return true
//			}
//		}
//		return false
//	}

package auth

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// JWT secret (from .env)
var jwtSecret = []byte(os.Getenv("AUTH_SECRET_KEY"))

type contextKey string

const (
	userContextKey    = contextKey("auth_user")
	allowedBucketsKey = contextKey("allowed_buckets")
)

// ----------------------
// Context Helpers
// ----------------------

func WithUserContext(ctx context.Context, user *Identity) context.Context {
	return context.WithValue(ctx, userContextKey, user)
}

func GetUserFromContext(ctx context.Context) (*Identity, bool) {
	u, ok := ctx.Value(userContextKey).(*Identity)
	return u, ok
}

func WithAllowedBuckets(ctx context.Context, buckets []string) context.Context {
	return context.WithValue(ctx, allowedBucketsKey, buckets)
}

func GetAllowedBucketsFromContext(ctx context.Context) []string {
	if v := ctx.Value(allowedBucketsKey); v != nil {
		if b, ok := v.([]string); ok {
			return b
		}
	}
	return []string{}
}

// ----------------------
// Main Auth Middleware
// ----------------------

func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var (
			user           *Identity
			allowedBuckets []string
		)

		authHeader := r.Header.Get("Authorization")

		// 1️⃣ JWT Bearer token
		if strings.HasPrefix(authHeader, "Bearer ") {
			tokenString := strings.TrimPrefix(authHeader, "Bearer ")
			claims := jwt.MapClaims{}

			token, err := jwt.ParseWithClaims(tokenString, &claims, func(token *jwt.Token) (interface{}, error) {
				if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
					return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
				}
				return jwtSecret, nil
			})
			if err != nil || !token.Valid {
				JsonResponse(w, JsonDataResponse{Success: false, Message: "Invalid or expired token"}, http.StatusUnauthorized)
				return
			}

			// Check expiry
			if exp, ok := claims["exp"].(float64); ok && time.Unix(int64(exp), 0).Before(time.Now()) {
				JsonResponse(w, JsonDataResponse{Success: false, Message: "Token expired"}, http.StatusUnauthorized)
				return
			}

			// ✅ Auto-load the only user (full access)
			users, err := LoadAllUsers()
			if err != nil || len(users) == 0 {
				JsonResponse(w, JsonDataResponse{Success: false, Message: "No users configured"}, http.StatusUnauthorized)
				return
			}

			// ✅ Extract the first user safely from the map
			var firstUser *Identity
			for _, u := range users {
				uCopy := u // prevent referencing loop variable
				firstUser = &uCopy
				break
			}

			if firstUser == nil {
				JsonResponse(w, JsonDataResponse{Success: false, Message: "No users found"}, http.StatusUnauthorized)
				return
			}

			user = firstUser
			allowedBuckets = []string{"*"} // wildcard = all buckets

		} else {
			// 2️⃣ Fallback: Access Key + Secret Key
			ak := r.Header.Get("X-Amz-Access-Key")
			sk := r.Header.Get("X-Amz-Secret-Key")

			if ak == "" || sk == "" {
				JsonResponse(w, JsonDataResponse{Success: false, Message: "Missing access key or secret key"}, http.StatusUnauthorized)
				return
			}

			ok, usr, crd, err := VerifyKeys(ak, sk)
			if err != nil {
				JsonResponse(w, JsonDataResponse{Success: false, Message: "Internal error during authentication"}, http.StatusInternalServerError)
				return
			}
			if !ok || usr == nil || crd == nil {
				JsonResponse(w, JsonDataResponse{Success: false, Message: "Unauthorized"}, http.StatusUnauthorized)
				return
			}

			user = usr
			allowedBuckets = crd.AllowedBuckets
		}

		// ✅ Store user & allowed buckets in context
		ctx := WithUserContext(r.Context(), user)
		ctx = WithAllowedBuckets(ctx, allowedBuckets)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// ----------------------
// Verify Keys
// ----------------------

func VerifyKeys(ak, sk string) (bool, *Identity, *Credentials, error) {
	users, err := LoadAllUsers()
	if err != nil {
		return false, nil, nil, err
	}

	for _, user := range users {
		if user.Credentials.AccessKey == ak && user.Credentials.SecretKey == sk {
			return true, &user, &user.Credentials, nil
		}
		for _, extra := range user.ExtraKeys {
			if extra.AccessKey == ak && extra.SecretKey == sk {
				if len(extra.AllowedBuckets) == 0 && len(user.Credentials.AllowedBuckets) > 0 {
					extra.AllowedBuckets = user.Credentials.AllowedBuckets
				}
				return true, &user, &extra, nil
			}
		}
	}
	return false, nil, nil, nil
}

// ----------------------
// Bucket Permission Checker
// ----------------------

func CheckBucketPermission(r *http.Request, bucket string) bool {
	if bucket == "" {
		return false
	}
	allowed := GetAllowedBucketsFromContext(r.Context())

	// ✅ Allow all buckets if wildcard present
	for _, b := range allowed {
		if b == "*" || b == bucket {
			return true
		}
	}
	return false
}

// SafeUser struct — only exposes non-sensitive info to the frontend
type SafeUser struct {
	Username       string `json:"Username"`
	Email          string `json:"Email,omitempty"`
	Companyname    string `json:"Companyname,omitempty"`
	IsAdmin        bool   `json:"is_admin"`
	OrphanInterval int    `json:"orphan_interval"` // interval in seconds

}

func GetAllUsersHandler(w http.ResponseWriter, r *http.Request) {
	authHeader := r.Header.Get("Authorization")
	if !strings.HasPrefix(authHeader, "Bearer ") {
		JsonResponse(w, map[string]interface{}{
			"success": false,
			"message": "Missing or invalid token",
		})
		return
	}

	tokenString := strings.TrimPrefix(authHeader, "Bearer ")

	// Parse and validate JWT token
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		return jwtSecret, nil
	})
	if err != nil || !token.Valid {
		JsonResponse(w, map[string]interface{}{
			"success": false,
			"message": "Invalid or expired token",
		})
		return
	}

	// Extract username from token claims
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		JsonResponse(w, map[string]interface{}{
			"success": false,
			"message": "Invalid token claims",
		})
		return
	}

	username, _ := claims["username"].(string)

	// Load all users
	users, err := LoadAllUsers()
	if err != nil {
		JsonResponse(w, map[string]interface{}{
			"success": false,
			"message": "Failed to load users",
		})
		return
	}

	// ✅ Check if the token's user still exists
	if _, exists := users[username]; !exists {
		JsonResponse(w, map[string]interface{}{
			"success": false,
			"message": "User not found or deleted. Please log in again.",
		})
		return
	}

	// Build safe user list
	safeUsers := make(map[string]SafeUser)
	for uname, u := range users {
		safeUsers[uname] = SafeUser{
			Username:       u.Username,
			Email:          u.Email,
			Companyname:    u.Companyname,
			IsAdmin:        u.IsAdmin,
			OrphanInterval: u.OrphanInterval,
		}
	}

	JsonResponse(w, map[string]interface{}{
		"success": true,
		"users":   safeUsers,
	})
}
