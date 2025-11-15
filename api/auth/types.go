package auth

import "time"

// ---------- STRUCTS ----------

type Credential struct {
	AccessKey string `json:"accessKey"`
	SecretKey string `json:"secretKey"`
}

type Identity struct {
	Username       string
	Password       string
	Email          string
	Companyname    string
	Version        int           `json:"version"`
	Policy         string        `json:"policy"`
	Status         string        `json:"status"` // enabled / disabled
	Credentials    Credentials   // primary AK/SK
	UpdatedAt      time.Time     `json:"updated_at"` // ✅ Add this line
	CreatedAt      time.Time     `json:"created_at"`
	IsAdmin        bool          `json:"is_admin"`
	ExtraKeys      []Credentials // Additional AK/SK pairs
	OrphanInterval int           `json:"orphan_interval"` // interval in seconds
}

type Policy struct {
	Version   string       `json:"Version"`
	Statement []PolicyStmt `json:"Statement"`
}

type PolicyStmt struct {
	Effect   string   `json:"Effect"`
	Action   []string `json:"Action"`
	Resource []string `json:"Resource"`
}

type XLMeta struct {
	Version int    `json:"version"`
	Format  string `json:"format"`
	Stat    struct {
		Size     int64  `json:"size"`
		ModTime  string `json:"modTime"`
		ETag     string `json:"etag"`
		Filename string `json:"filename"`
	} `json:"stat"`
	Erasure struct {
		Algorithm string `json:"algorithm"`
		Parts     []struct {
			Number int    `json:"number"`
			Size   int64  `json:"size"`
			ETag   string `json:"etag"`
		} `json:"parts"`
	} `json:"erasure"`
}

type JsonDataResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}
