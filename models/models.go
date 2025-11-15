package models

import "time"

// type Auth struct {
// 	AccessKey string `json:"accessKey"`
// 	SecretKey string `json:"secretKey"`
// }

type Auth struct {
	SecretKey string `json:"secretKey"`
	AccessKey string `json:"accessKey"`
	Username  string `json:"username"`
	Password  string `json:"password"` // <-- add this
}

type FileMeta struct {
	Filename string    `json:"filename"`
	Bucket   string    `json:"bucket"`
	Uploaded time.Time `json:"uploaded"`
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
