package file

// import "time"

// ---------- STRUCTS ----------

type Credential struct {
	AccessKey string `json:"accessKey"`
	SecretKey string `json:"secretKey"`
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
		MimeType string `json:"mimeType"` // ✅ Add this line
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

// type Document struct {
// 	Name     string `json:"name"`
// 	Type     string `json:"type"`
// 	Size     int64  `json:"size"`
// 	Modified string `json:"modified"`
// 	URL      string `json:"url"`
// }

// Document represents each file or folder item
type Document struct {
	Name     string `json:"name"`
	Type     string `json:"type"` // "file" or "folder"
	Size     int64  `json:"size"`
	Modified string `json:"modified"`
	URL      string `json:"url"`
}

type ListResponse struct {
	Success bool       `json:"success"`
	Bucket  string     `json:"bucket"`
	Data    []Document `json:"data"`
}

// StatInfo holds file statistics
type StatInfo struct {
	Filename string `json:"filename"`
	Size     int64  `json:"size"`
	ModTime  string `json:"modTime"`
	ETag     string `json:"etag"`
	MimeType string `json:"mimeType"`
}

// Erasure stores shard / parity info (even if unused for now)
type Erasure struct {
	Algorithm string `json:"algorithm"`
	Parts     []struct {
		Number int    `json:"number"`
		Size   int64  `json:"size"`
		ETag   string `json:"etag"`
	} `json:"parts"`
}
