package bucket

import (
	"encoding/json"

	"S3_SERVER/api/auth"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/gorilla/mux"
)

const (
	StoragePath   = "./storage"
	BucketMetaDir = "config.sys/data"
)

// request struct
type CreateBucketRequest struct {
	Bucket string `json:"bucket"`
}

// ---------- CREATE BUCKET ----------
func CreateBucketHandler(w http.ResponseWriter, r *http.Request) {
	var req CreateBucketRequest

	// Decode JSON body
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil || req.Bucket == "" {
		auth.SaveLog(auth.LogEvent{
			Time:    time.Now(),
			Action:  "create-bucket",
			Bucket:  req.Bucket,
			Status:  "failed",
			Message: "Bucket name missing",
		})
		auth.JsonResponse(w, BucketResponse{Success: false, Message: "Bucket name required"})
		return
	}

	bucketPath := filepath.Join(StoragePath, req.Bucket)

	// Check if bucket already exists
	if _, err := os.Stat(bucketPath); err == nil {
		auth.JsonResponse(w, BucketResponse{
			Success: false,
			Message: "Bucket already exists",
		})
		return
	}

	// Create new bucket
	if err := os.MkdirAll(bucketPath, 0755); err != nil {
		auth.JsonResponse(w, BucketResponse{Success: false, Message: "Failed to create bucket"})
		return
	}
	auth.SaveLog(auth.LogEvent{
		Time:    time.Now(),
		Action:  "create-bucket",
		Bucket:  req.Bucket,
		Status:  "success",
		Message: "Bucket created successfully",
	})

	auth.JsonResponse(w, BucketResponse{
		Success: true,
		Message: "Bucket created successfully",
	})
}

// ---------- CREATE SUBFOLDER ----------
func CreateSubFolderHandler(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)

	bucket := params["bucket"]
	folderPath := params["folderPath"] // supports nested paths like photos/2025/jan
	println(bucket, "kusagflsidgf", folderPath)
	if bucket == "" || folderPath == "" {
		auth.JsonResponse(w, BucketResponse{
			Success: false,
			Message: "Bucket and folder path are required",
		})
		return
	}

	// Construct base bucket path
	bucketBasePath := filepath.Join(StoragePath, bucket)

	// Ensure bucket exists
	if _, err := os.Stat(bucketBasePath); os.IsNotExist(err) {
		auth.JsonResponse(w, BucketResponse{
			Success: false,
			Message: "Bucket does not exist",
		})
		return
	}

	// Construct full nested folder path
	fullFolderPath := filepath.Join(bucketBasePath, folderPath)

	// Check if folder already exists
	if _, err := os.Stat(fullFolderPath); err == nil {
		auth.JsonResponse(w, BucketResponse{
			Success: false,
			Message: "Folder already exists",
		})
		return
	}

	// Create folder(s)
	if err := os.MkdirAll(fullFolderPath, 0755); err != nil {
		auth.SaveLog(auth.LogEvent{
			Time:    time.Now(),
			Action:  "create-subfolder",
			Bucket:  bucket,
			Status:  "failed",
			Message: "Failed to create folder",
		})

		auth.JsonResponse(w, BucketResponse{
			Success: false,
			Message: "Failed to create folder",
		})
		return
	}

	// Log success
	auth.SaveLog(auth.LogEvent{
		Time:    time.Now(),
		Action:  "create-subfolder",
		Bucket:  bucket,
		Status:  "success",
		Message: "Folder created successfully: " + folderPath,
	})

	auth.JsonResponse(w, BucketResponse{
		Success: true,
		Message: "Folder created successfully",
	})
}

func DeleteBucketHandler(w http.ResponseWriter, r *http.Request) {
	var req CreateBucketRequest

	// Decode JSON body
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil || req.Bucket == "" {
		auth.SaveLog(auth.LogEvent{
			Time:    time.Now(),
			Action:  "Bucket name missing",
			Bucket:  req.Bucket,
			Status:  "failed",
			Message: "Bucket name missing",
		})
		auth.JsonResponse(w, BucketResponse{Success: false, Message: "Bucket name required"})
		return
	}

	bucketPath := filepath.Join(StoragePath, req.Bucket)

	// Check if bucket exists
	if _, err := os.Stat(bucketPath); os.IsNotExist(err) {
		auth.SaveLog(auth.LogEvent{
			Time:    time.Now(),
			Action:  "delete-bucket",
			Bucket:  req.Bucket,
			Status:  "failed",
			Message: "Bucket does not exist",
		})
		auth.JsonResponse(w, BucketResponse{
			Success: false,
			Message: "Bucket does not exist",
		})
		return
	}

	// Delete bucket directory (recursively)
	if err := os.RemoveAll(bucketPath); err != nil {
		auth.SaveLog(auth.LogEvent{
			Time:    time.Now(),
			Action:  "delete-bucket",
			Bucket:  req.Bucket,
			Status:  "failed",
			Message: "Failed to delete bucket",
		})
		auth.JsonResponse(w, BucketResponse{
			Success: false,
			Message: "Failed to delete bucket",
		})
		return
	}

	// Log success
	auth.SaveLog(auth.LogEvent{
		Time:    time.Now(),
		Action:  "delete-bucket",
		Bucket:  req.Bucket,
		Object:  "aLL objects deleted",
		Status:  "success",
		Message: "Bucket deleted successfully",
	})

	auth.JsonResponse(w, BucketResponse{
		Success: true,
		Message: "Bucket deleted successfully",
	})
}

// ---------- LIST BUCKETS ----------
func ListBucketsHandler(w http.ResponseWriter, r *http.Request) {
	// Read all directories inside the storage path
	entries, err := os.ReadDir(StoragePath)
	if err != nil {
		auth.JsonResponse(w, BucketResponse{
			Success: false,
			Message: "Failed to read storage directory",
		})
		return
	}

	// Prepare list of bucket names
	var buckets []string
	for _, entry := range entries {
		if entry.IsDir() {
			buckets = append(buckets, entry.Name())
		}
	}

	if len(buckets) == 0 {
		auth.JsonResponse(w, BucketResponse{
			Success: true,
			Message: "No buckets found",
			Data:    []string{},
		})
		return
	}

	auth.JsonResponse(w, BucketResponse{
		Success: true,
		Message: "Buckets fetched successfully",
		Data:    buckets,
	})
}

// ListDocumentsHandler lists all documents inside a specific bucket
func ListDocumentsHandler(w http.ResponseWriter, r *http.Request) {
	bucket := r.URL.Query().Get("bucket")

	if bucket == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"message": "bucket name is required",
		})
		return
	}

	bucketPath := filepath.Join(StoragePath, bucket)

	// Check if bucket exists
	if _, err := os.Stat(bucketPath); os.IsNotExist(err) {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"message": "bucket not found",
		})
		return
	}

	// Read all entries (objects) in the bucket directory
	entries, err := os.ReadDir(bucketPath)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"message": "failed to read bucket directory: " + err.Error(),
		})
		return
	}

	var documents []map[string]interface{}

	for _, entry := range entries {
		if entry.IsDir() {
			objectDir := filepath.Join(bucketPath, entry.Name())
			metaPath := filepath.Join(objectDir, "xl.meta")

			info := map[string]interface{}{
				"name":     entry.Name(),
				"modified": "",
				"size":     0,
			}

			// Try to read xl.meta for file details
			if metaBytes, err := os.ReadFile(metaPath); err == nil {
				var meta struct {
					Stat struct {
						Size     int64  `json:"size"`
						ModTime  string `json:"modTime"`
						Filename string `json:"filename"`
					} `json:"stat"`
				}
				if err := json.Unmarshal(metaBytes, &meta); err == nil {
					info["name"] = meta.Stat.Filename
					info["size"] = meta.Stat.Size
					info["modified"] = meta.Stat.ModTime
				}
			} else {
				// Fallback: use folder info if meta not found
				if stat, err := os.Stat(objectDir); err == nil {
					info["modified"] = stat.ModTime().Format(time.RFC3339)
				}
			}

			documents = append(documents, info)
		}
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"success":   true,
		"bucket":    bucket,
		"documents": documents,
	})
}
