package auth

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"net/http"
)

// func JsonResponse(w http.ResponseWriter, data interface{}) {
// 	w.Header().Set("Content-Type", "application/json")
// 	json.NewEncoder(w).Encode(data)
// }

// JsonResponse writes a JSON response with a given status code
func JsonResponse(w http.ResponseWriter, data interface{}, statusCode ...int) {
	w.Header().Set("Content-Type", "application/json")

	// Default status = 200 OK
	code := http.StatusOK
	if len(statusCode) > 0 {
		code = statusCode[0]
	}

	w.WriteHeader(code)
	json.NewEncoder(w).Encode(data)
}

// GenerateKeys generates a unique AccessKey and SecretKey pair
func GenerateKeys() (string, string, error) {
	// Access Key: 20 characters (alphanumeric)
	ak, err := generateRandomString(20)
	if err != nil {
		return "", "", err
	}

	// Secret Key: 40 characters (alphanumeric + symbols)
	sk, err := generateRandomString(40)
	if err != nil {
		return "", "", err
	}

	return ak, sk, nil
}

// generateRandomString generates a URL-safe base64 string of given length
func generateRandomString(length int) (string, error) {
	bytes := make([]byte, length)
	_, err := rand.Read(bytes)
	if err != nil {
		return "", err
	}

	// Encode to URL-safe base64 and trim to requested length
	str := base64.RawURLEncoding.EncodeToString(bytes)
	if len(str) > length {
		str = str[:length]
	}
	return str, nil
}

// Example usage:
// ak, sk, _ := GenerateKeys()
// fmt.Println("Access Key:", ak)
// fmt.Println("Secret Key:", sk)

// ReadActiveLicense reads the license from file and returns the object
