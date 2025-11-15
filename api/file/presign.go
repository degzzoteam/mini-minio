package file

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"time"
)

var signingSecret = []byte("YOUR_SUPER_SECRET_KEY") // choose a secure random key

func GenerateSignedURL(baseURL, bucket, object string, validFor time.Duration) string {
	expiry := time.Now().Add(validFor).Unix()
	data := fmt.Sprintf("%s/%s?%d", bucket, object, expiry)

	h := hmac.New(sha256.New, signingSecret)
	h.Write([]byte(data))
	signature := base64.URLEncoding.EncodeToString(h.Sum(nil))

	return fmt.Sprintf("%s/view/%s/%s?token=%s&expires=%d",
		baseURL, bucket, object, signature, expiry)
}
