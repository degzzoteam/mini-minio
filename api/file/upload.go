package file

import (
	"S3_SERVER/api/analytics"
	"S3_SERVER/models"
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"image"
	"image/jpeg"

	// "image/png"
	"io"

	// "log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"S3_SERVER/api/auth"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

const StoragePath = "./storage"

type BucketResponse struct {
	Bucket  string     `json:"bucket"`
	Data    []Document `json:"data"`
	Path    string     `json:"path"`
	Success bool       `json:"success"`
}

// // Helper: calculate current storage used in storage path
// func GetCurrentStorageUsage(storagePath string) int64 {
// 	var total int64
// 	filepath.Walk(storagePath, func(_ string, info os.FileInfo, err error) error {
// 		if err == nil && !info.IsDir() {
// 			total += info.Size()
// 		}
// 		return nil
// 	})
// 	return total
// }

// UploadHandler handles file upload with optional image compression by target size (in KB)
func UploadHandler(w http.ResponseWriter, r *http.Request) {
	// Parse form (500MB limit)
	if err := r.ParseMultipartForm(500 << 20); err != nil {
		JsonResponse(w, JsonDataResponse{Success: false, Message: "Failed to parse form: " + err.Error()}, http.StatusBadRequest)
		return
	}

	bucket := r.FormValue("bucket")
	if bucket == "" {
		JsonResponse(w, JsonDataResponse{Success: false, Message: "Bucket required"}, http.StatusBadRequest)
		return
	}

	// --- Check if bucket exists ---
	bucketDir := filepath.Join(StoragePath, bucket)
	if info, err := os.Stat(bucketDir); os.IsNotExist(err) || !info.IsDir() {
		JsonResponse(w, JsonDataResponse{
			Success: false,
			Message: fmt.Sprintf("Bucket '%s' is not created", bucket),
		}, http.StatusBadRequest)
		return
	}
	bucketName := bucket
	// Debug logs (for development)
	fmt.Println("🔍 Checking bucket permission for:", bucketName)
	fmt.Println("Request Headers -> AccessKey:", r.Header.Get("X-Amz-Access-Key"))
	fmt.Println("Allowed Buckets (from context):", auth.GetAllowedBucketsFromContext(r.Context()))

	// Permission check
	if !auth.CheckBucketPermission(r, bucketName) {
		JsonResponse(w, JsonDataResponse{
			Success: false,
			Message: fmt.Sprintf("Access denied for bucket '%s'. Check your AccessKey permissions.", bucketName),
		}, http.StatusForbidden)
		return
	}

	// Optional target size in KB
	targetSizeKB := 0
	if sizeStr := r.FormValue("quality"); sizeStr != "" {
		if kb, err := strconv.Atoi(sizeStr); err == nil && kb > 0 {
			targetSizeKB = kb
		}
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		JsonResponse(w, JsonDataResponse{Success: false, Message: "File required: " + err.Error()}, http.StatusBadRequest)
		return
	}
	defer file.Close()

	// --- Determine final filename ---
	requestedName := r.FormValue("filename") // optional new name

	ext := filepath.Ext(header.Filename)
	finalName := ""
	if requestedName != "" {
		finalName = requestedName
		if filepath.Ext(finalName) == "" {
			finalName += ext
		}
	} else {
		finalName = header.Filename
	}

	fileBytes, err := io.ReadAll(file)
	if err != nil {
		JsonResponse(w, JsonDataResponse{Success: false, Message: "Failed to read file: " + err.Error()}, http.StatusInternalServerError)
		return
	}
	lowerName := strings.ToLower(finalName)
	mimeType := header.Header.Get("Content-Type")
	finalBytes := fileBytes

	// --- Image compression (by target size in KB) ---
	if strings.HasPrefix(mimeType, "image/") ||
		strings.HasSuffix(lowerName, ".jpg") || strings.HasSuffix(lowerName, ".jpeg") ||
		strings.HasSuffix(lowerName, ".png") {

		if targetSizeKB > 0 {
			img, format, err := image.Decode(bytes.NewReader(fileBytes))
			if err != nil {
				JsonResponse(w, JsonDataResponse{Success: false, Message: "Failed to decode image: " + err.Error()}, http.StatusInternalServerError)
				return
			}

			var buf bytes.Buffer
			quality := 95 // start with high quality

			// iterative compression until target size reached
			for quality > 10 {
				buf.Reset()
				switch format {
				case "jpeg", "jpg":
					if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: quality}); err != nil {
						JsonResponse(w, JsonDataResponse{Success: false, Message: "JPEG encode failed: " + err.Error()}, http.StatusInternalServerError)
						return
					}
				case "png":
					// PNG doesn’t compress with quality; fallback to JPEG compression
					if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: quality}); err != nil {
						JsonResponse(w, JsonDataResponse{Success: false, Message: "PNG encode failed: " + err.Error()}, http.StatusInternalServerError)
						return
					}
				default:
					buf.Write(fileBytes)
				}

				if buf.Len() <= targetSizeKB*1024 {
					break
				}
				quality -= 5
			}
			finalBytes = buf.Bytes()
		}
	}

	// Check storage limit
	fileSize := int64(len(finalBytes))

	// Check storage limit
	if err := auth.CheckStorageLimit(fileSize, StoragePath); err != nil {
		JsonResponse(w, JsonDataResponse{Success: false, Message: err.Error()}, http.StatusForbidden)
		return
	}

	// // --- Prepare directories ---
	// bucketDir := filepath.Join(StoragePath, bucket)
	// os.MkdirAll(bucketDir, 0755)

	objectDir := filepath.Join(bucketDir, finalName)
	isUpdate := false
	if _, err := os.Stat(objectDir); err == nil {
		isUpdate = true
		os.RemoveAll(objectDir)
	}

	os.MkdirAll(objectDir, 0755)

	// Save file in UUID folder
	uuidDir := filepath.Join(objectDir, uuid.New().String())
	os.MkdirAll(uuidDir, 0755)
	partPath := filepath.Join(uuidDir, "part.1")
	dst, _ := os.Create(partPath)
	defer dst.Close()
	size, _ := dst.Write(finalBytes)

	// --- Metadata ---
	etag := fmt.Sprintf("%x", sha256.Sum256([]byte(finalName+time.Now().String())))
	xl := models.XLMeta{
		Version: 1,
		Format:  "xl",
	}
	xl.Stat.Size = int64(size)
	xl.Stat.ModTime = time.Now().UTC().Format(time.RFC3339)
	xl.Stat.ETag = etag
	xl.Stat.Filename = finalName
	xl.Erasure.Algorithm = "none"
	xl.Erasure.Parts = append(xl.Erasure.Parts, struct {
		Number int    `json:"number"`
		Size   int64  `json:"size"`
		ETag   string `json:"etag"`
	}{Number: 1, Size: int64(size), ETag: etag})

	metaPath := filepath.Join(objectDir, "xl.meta")
	metaData, _ := json.MarshalIndent(xl, "", "  ")
	os.WriteFile(metaPath, metaData, 0644)
	// Increment write ops
	analytics.IncrementBucketWriteOps(bucket)

	// --- Response ---
	message := "file uploaded successfully"
	action := "upload"
	if isUpdate {
		message = "file updated successfully"
		action = "update"
	}

	auth.SaveLog(auth.LogEvent{
		Time:    time.Now(),
		Action:  action,
		Bucket:  bucket,
		Object:  fmt.Sprintf("single file - %s", finalName),
		Status:  "success",
		Message: message,
	})

	resp := map[string]interface{}{
		"success":  true,
		"message":  message,
		"bucket":   bucket,
		"object":   finalName,
		"size":     size,
		"url":      fmt.Sprintf("%s/%s", bucket, finalName),
		"metaFile": metaPath,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// UploadHandlerBin handles binary file upload (like MinIO / S3)
// UploadHandlerBin handles binary file upload (like MinIO / S3)
func UploadHandlerBin(w http.ResponseWriter, r *http.Request) {
	bucket := mux.Vars(r)["bucket"]
	objectName := mux.Vars(r)["object"]

	if bucket == "" || objectName == "" {
		JsonResponse(w, JsonDataResponse{Success: false, Message: "Bucket and object name required"}, http.StatusBadRequest)
		return
	}

	// --- Check if bucket exists ---
	bucketDir := filepath.Join(StoragePath, bucket)
	if info, err := os.Stat(bucketDir); os.IsNotExist(err) || !info.IsDir() {
		JsonResponse(w, JsonDataResponse{
			Success: false,
			Message: fmt.Sprintf("Bucket '%s' not found", bucket),
		}, http.StatusBadRequest)
		return
	}

	// --- Read raw binary file bytes ---
	fileBytes, err := io.ReadAll(r.Body)
	if err != nil {
		JsonResponse(w, JsonDataResponse{Success: false, Message: "Failed to read file: " + err.Error()}, http.StatusInternalServerError)
		return
	}
	defer r.Body.Close()

	// --- Detect MIME type (for info only, not for renaming) ---
	mimeType := http.DetectContentType(fileBytes)

	// --- Use manual filename directly (no auto-extension) ---
	finalName := objectName
	finalBytes := fileBytes

	// --- Create object directory ---
	objectDir := filepath.Join(bucketDir, finalName)
	isUpdate := false
	if _, err := os.Stat(objectDir); err == nil {
		isUpdate = true
		os.RemoveAll(objectDir)
	}
	os.MkdirAll(objectDir, 0755)

	// --- Save file part ---
	uuidDir := filepath.Join(objectDir, uuid.New().String())
	os.MkdirAll(uuidDir, 0755)
	partPath := filepath.Join(uuidDir, "part.1")

	dst, err := os.Create(partPath)
	if err != nil {
		JsonResponse(w, JsonDataResponse{Success: false, Message: "Failed to save file: " + err.Error()}, http.StatusInternalServerError)
		return
	}
	defer dst.Close()

	size, err := dst.Write(finalBytes)
	if err != nil {
		JsonResponse(w, JsonDataResponse{Success: false, Message: "Failed to write file: " + err.Error()}, http.StatusInternalServerError)
		return
	}

	// --- Create metadata (xl.meta) ---
	etag := fmt.Sprintf("%x", sha256.Sum256([]byte(finalName+time.Now().String())))
	var xl XLMeta
	xl.Version = 1
	xl.Format = "xl"
	xl.Stat.Size = int64(size)
	xl.Stat.ModTime = time.Now().UTC().Format(time.RFC3339)
	xl.Stat.ETag = etag
	xl.Stat.Filename = finalName
	xl.Erasure.Algorithm = "none"
	xl.Erasure.Parts = append(xl.Erasure.Parts, struct {
		Number int    `json:"number"`
		Size   int64  `json:"size"`
		ETag   string `json:"etag"`
	}{Number: 1, Size: int64(size), ETag: etag})

	metaPath := filepath.Join(objectDir, "xl.meta")
	metaData, _ := json.MarshalIndent(xl, "", "  ")
	os.WriteFile(metaPath, metaData, 0644)

	// --- Log analytics ---
	analytics.IncrementBucketWriteOps(bucket)

	message := "file uploaded successfully"
	action := "upload"
	if isUpdate {
		message = "file updated successfully"
		action = "update"
	}

	auth.SaveLog(auth.LogEvent{
		Time:    time.Now(),
		Action:  action,
		Bucket:  bucket,
		Object:  finalName,
		Status:  "success",
		Message: message,
	})

	resp := map[string]interface{}{
		"success":  true,
		"message":  message,
		"bucket":   bucket,
		"object":   finalName,
		"mime":     mimeType,
		"size":     size,
		"url":      fmt.Sprintf("%s/%s", bucket, finalName),
		"metaFile": metaPath,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// UploadMultipleHandler handles multiple files upload (supports folder uploads & target-size compression)
func UploadMultipleHandler(w http.ResponseWriter, r *http.Request) {

	// err := r.ParseMultipartForm(500 << 20) // 500MB
	// if err != nil {
	// 	JsonResponse(w, JsonDataResponse{Success: false, Message: "Failed to parse form: " + err.Error()}, http.StatusBadRequest)
	// 	return
	// }

	bucket := r.FormValue("bucket")
	if bucket == "" {
		JsonResponse(w, JsonDataResponse{Success: false, Message: "Bucket required"}, http.StatusBadRequest)
		return
	}
	bucketName := bucket
	// Debug logs (for development)
	fmt.Println("🔍 Checking bucket permission for:", bucketName)
	fmt.Println("Request Headers -> AccessKey:", r.Header.Get("X-Amz-Access-Key"))
	fmt.Println("Allowed Buckets (from context):", auth.GetAllowedBucketsFromContext(r.Context()))

	// Permission check
	if !auth.CheckBucketPermission(r, bucketName) {
		JsonResponse(w, JsonDataResponse{
			Success: false,
			Message: fmt.Sprintf("Access denied for bucket '%s'. Check your AccessKey permissions.", bucketName),
		}, http.StatusForbidden)
		return
	}

	// Optional target file size (in KB)
	targetSizeStr := r.FormValue("quality") // e.g. "200" means compress to ~200 KB
	var targetSizeKB int64
	if targetSizeStr != "" {
		if val, err := strconv.ParseInt(targetSizeStr, 10, 64); err == nil {
			targetSizeKB = val
		}
	}

	bucketDir := filepath.Join(StoragePath, bucket)
	os.MkdirAll(bucketDir, 0755)

	files := r.MultipartForm.File["files"]
	if len(files) == 0 {
		JsonResponse(w, JsonDataResponse{Success: false, Message: "No files selected"}, http.StatusBadRequest)
		return
	}

	results := []map[string]interface{}{}

	for _, header := range files {
		file, err := header.Open()
		if err != nil {
			continue
		}
		defer file.Close()

		filename := filepath.Base(header.Filename)
		fileBytes, err := io.ReadAll(file)
		if err != nil {
			continue
		}

		lowerName := strings.ToLower(filename)
		mimeType := header.Header.Get("Content-Type")
		finalBytes := fileBytes

		// Check storage limit
		fileSize := int64(len(finalBytes))

		// Check storage limit
		if err := auth.CheckStorageLimit(fileSize, StoragePath); err != nil {
			JsonResponse(w, JsonDataResponse{Success: false, Message: err.Error()}, http.StatusForbidden)
			return
		}

		// --- Image compression to target size (in KB) ---
		if strings.HasPrefix(mimeType, "image/") ||
			strings.HasSuffix(lowerName, ".jpg") || strings.HasSuffix(lowerName, ".jpeg") ||
			strings.HasSuffix(lowerName, ".png") {

			if targetSizeKB > 0 {
				img, _, err := image.Decode(bytes.NewReader(fileBytes)) // fixed
				if err == nil {
					var buf bytes.Buffer
					quality := 90
					targetBytes := targetSizeKB * 1024
					for {
						buf.Reset()
						jpeg.Encode(&buf, img, &jpeg.Options{Quality: quality})
						if int64(buf.Len()) <= targetBytes || quality <= 10 {
							break
						}
						quality -= 5
					}
					finalBytes = buf.Bytes()
				}
			}

		}

		// --- Prepare object directory ---
		objectDir := filepath.Join(bucketDir, filename)
		isUpdate := false
		if _, err := os.Stat(objectDir); err == nil {
			isUpdate = true
			os.RemoveAll(objectDir)
		}
		os.MkdirAll(objectDir, 0755)

		// Save file in UUID folder
		uuidDir := filepath.Join(objectDir, uuid.New().String())
		os.MkdirAll(uuidDir, 0755)
		partPath := filepath.Join(uuidDir, "part.1")

		dst, _ := os.Create(partPath)
		defer dst.Close()
		size, _ := dst.Write(finalBytes)

		// --- Metadata ---
		etag := fmt.Sprintf("%x", sha256.Sum256([]byte(filename+time.Now().String())))
		xl := models.XLMeta{
			Version: 1,
			Format:  "xl",
		}
		xl.Stat.Size = int64(size)
		xl.Stat.ModTime = time.Now().UTC().Format(time.RFC3339)
		xl.Stat.ETag = etag
		xl.Stat.Filename = filename
		xl.Erasure.Algorithm = "none"
		xl.Erasure.Parts = append(xl.Erasure.Parts, struct {
			Number int    `json:"number"`
			Size   int64  `json:"size"`
			ETag   string `json:"etag"`
		}{Number: 1, Size: int64(size), ETag: etag})

		metaPath := filepath.Join(objectDir, "xl.meta")
		metaData, _ := json.MarshalIndent(xl, "", "  ")
		os.WriteFile(metaPath, metaData, 0644)
		// --- Response ---
		message := "file uploaded successfully"
		action := "upload"
		if isUpdate {
			message = "file updated successfully"
			action = "update"
		}

		auth.SaveLog(auth.LogEvent{
			Time:    time.Now(),
			Action:  action,
			Bucket:  bucket,
			Object:  filename,
			Status:  "success",
			Message: message,
		})

		results = append(results, map[string]interface{}{
			"object":   filename,
			"size":     size,
			"bucket":   bucket,
			"message":  message,
			"metaFile": metaPath,
			"url":      fmt.Sprintf("%s/%s", bucket, filename),
		})
	}

	resp := map[string]interface{}{
		"success": true,
		"results": results,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// ListDocumentsHandler lists all documents inside a specific bucket
// ListDocumentsHandler lists all objects/folders inside a given path within a bucket
func ListDocumentsHandler(w http.ResponseWriter, r *http.Request) {
	bucket := r.URL.Query().Get("bucket")
	prefix := r.URL.Query().Get("prefix")

	if bucket == "" {
		http.Error(w, "Bucket name required", http.StatusBadRequest)
		return
	}

	basePath := filepath.Join(StoragePath, bucket)
	if _, err := os.Stat(basePath); os.IsNotExist(err) {
		http.Error(w, fmt.Sprintf("Bucket '%s' not found", bucket), http.StatusNotFound)
		return
	}

	targetPath := filepath.Join(basePath, prefix)
	entries, err := os.ReadDir(targetPath)
	if err != nil {
		http.Error(w, "Failed to read directory: "+err.Error(), http.StatusInternalServerError)
		return
	}

	var data []Document
	for _, entry := range entries {
		fullPath := filepath.Join(targetPath, entry.Name())
		doc := Document{
			Name: entry.Name(),
			URL:  filepath.Join(bucket, prefix, entry.Name()),
		}

		if entry.IsDir() {
			doc.Type = "folder"
			if stat, err := os.Stat(fullPath); err == nil {
				doc.Modified = stat.ModTime().Format(time.RFC3339)
			}
		} else {
			doc.Type = "file"
			if stat, err := os.Stat(fullPath); err == nil {
				doc.Size = stat.Size()
				doc.Modified = stat.ModTime().Format(time.RFC3339)
			}
		}
		data = append(data, doc)
	}

	resp := ListResponse{
		Success: true,
		Bucket:  bucket,
		Data:    data,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func ListFilesHandlerX(w http.ResponseWriter, r *http.Request) {
	bucket := r.URL.Query().Get("bucket")
	path := r.URL.Query().Get("path") // allow subfolder navigation
	if bucket == "" {
		http.Error(w, "Bucket name required", http.StatusBadRequest)
		return
	}

	basePath := filepath.Join(StoragePath, bucket, path)

	files, err := os.ReadDir(basePath)
	if err != nil {
		http.Error(w, fmt.Sprintf("Cannot open bucket '%s': %v", basePath, err), http.StatusInternalServerError)
		return
	}

	var list []Document

	for _, f := range files {
		fullPath := filepath.Join(basePath, f.Name())

		// --- check if this is a MinIO-style file folder (has xl.meta) ---
		metaFile := filepath.Join(fullPath, "xl.meta")
		isFile := false
		if _, err := os.Stat(metaFile); err == nil {
			isFile = true
		}

		info, _ := os.Stat(fullPath)

		item := Document{
			Name:     f.Name(),
			Size:     info.Size(),
			Modified: info.ModTime().Format(time.RFC3339),
			URL:      filepath.ToSlash(filepath.Join(bucket, f.Name())),
		}

		if isFile {
			item.Type = "file"
		} else {
			item.Type = "folder"
		}

		list = append(list, item)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"bucket":  bucket,
		"data":    list,
	})
}

// ListFilesHandler returns folders and files in a bucket or subfolder
func ListFilesHandlersX(w http.ResponseWriter, r *http.Request) {
	bucket := r.URL.Query().Get("bucket")
	if bucket == "" {
		http.Error(w, "Bucket name required", http.StatusBadRequest)
		return
	}

	// Optional: allow subfolder navigation using ?path=photos/
	subPath := r.URL.Query().Get("path")

	// Construct absolute path
	basePath := filepath.Join(StoragePath, bucket, subPath)

	files, err := os.ReadDir(basePath)
	if err != nil {
		http.Error(w, fmt.Sprintf("Cannot open path '%s': %v", basePath, err), http.StatusInternalServerError)
		return
	}

	var list []Document

	for _, f := range files {
		fullPath := filepath.Join(basePath, f.Name())

		// Check if this is a MinIO-style file folder (has xl.meta)
		metaFile := filepath.Join(fullPath, "xl.meta")
		isFile := false
		if _, err := os.Stat(metaFile); err == nil {
			isFile = true
		}

		info, _ := os.Stat(fullPath)

		// Compute URL relative to bucket
		relPath, err := filepath.Rel(filepath.Join(StoragePath, bucket), fullPath)
		if err != nil {
			relPath = f.Name() // fallback
		}

		item := Document{
			Name:     f.Name(),
			Size:     info.Size(),
			Modified: info.ModTime().Format(time.RFC3339),
			URL:      filepath.ToSlash(filepath.Join(bucket, relPath)), // <-- full path
		}

		if isFile {
			item.Type = "file"
		} else {
			item.Type = "folder"
		}

		list = append(list, item)
	}

	// ✅ Handle empty folders clearly
	if len(list) == 0 {
		response := map[string]interface{}{
			"bucket":  bucket,
			"data":    []Document{},
			"path":    subPath,
			"success": true,
			"message": "No files or folders found",
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
		return
	}

	response := BucketResponse{
		Bucket:  bucket,
		Data:    list,
		Path:    subPath,
		Success: true,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// ListFilesHandler returns folders and files in a bucket or subfolder
func ListFilesHandlers(w http.ResponseWriter, r *http.Request) {
	bucket := r.URL.Query().Get("bucket")
	if bucket == "" {
		http.Error(w, "Bucket name required", http.StatusBadRequest)
		return
	}

	subPath := r.URL.Query().Get("path")
	basePath := filepath.Join(StoragePath, bucket, subPath)

	// Try folder read
	files, err := os.ReadDir(basePath)
	if err != nil {
		// Return JSON instead of HTTP error
		response := map[string]interface{}{
			"bucket":  bucket,
			"data":    []Document{},
			"path":    subPath,
			"success": false,
			"message": fmt.Sprintf("Cannot open path '%s': %v", basePath, err),
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
		return
	}

	var list []Document

	for _, f := range files {
		fullPath := filepath.Join(basePath, f.Name())

		// MinIO file detection (folder-object)
		metaFile := filepath.Join(fullPath, "xl.meta")
		isFile := false
		if _, err := os.Stat(metaFile); err == nil {
			isFile = true
		}

		info, _ := os.Stat(fullPath)

		// Relative URL
		relPath, err := filepath.Rel(filepath.Join(StoragePath, bucket), fullPath)
		if err != nil {
			relPath = f.Name()
		}

		item := Document{
			Name:     f.Name(),
			Size:     info.Size(),
			Modified: info.ModTime().Format(time.RFC3339),
			URL:      filepath.ToSlash(filepath.Join(bucket, relPath)),
		}

		if isFile {
			item.Type = "file"
		} else {
			item.Type = "folder"
		}

		list = append(list, item)
	}

	// Empty folder response
	if len(list) == 0 {
		response := map[string]interface{}{
			"bucket":  bucket,
			"data":    []Document{},
			"path":    subPath,
			"success": true,
			"message": "No files or folders found",
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
		return
	}

	// Success response
	response := BucketResponse{
		Bucket:  bucket,
		Data:    list,
		Path:    subPath,
		Success: true,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// // UploadMultipleHandler handles multiple files upload (supports folder uploads)
// func UploadMultipleHandlerw(w http.ResponseWriter, r *http.Request) {

// 	bucket := r.FormValue("bucket")
// 	if bucket == "" {
// 		JsonResponse(w, JsonDataResponse{Success: false, Message: "Bucket required"}, http.StatusBadRequest)
// 		return
// 	}

// 	// Optional image quality
// 	qualityStr := r.FormValue("quality")
// 	quality := 75
// 	if qualityStr != "" {
// 		if q, err := strconv.Atoi(qualityStr); err == nil && q > 0 && q <= 100 {
// 			quality = q
// 		}
// 	}

// 	bucketDir := filepath.Join(StoragePath, bucket)
// 	os.MkdirAll(bucketDir, 0755)

// 	files := r.MultipartForm.File["files"] // "files" is the input name in form

// 	if len(files) == 0 {
// 		JsonResponse(w, JsonDataResponse{Success: false, Message: "No files selected"}, http.StatusBadRequest)
// 		return
// 	}

// 	results := []map[string]interface{}{}

// 	for _, header := range files {
// 		file, err := header.Open()
// 		if err != nil {
// 			continue
// 		}
// 		defer file.Close()

// 		filename := filepath.Base(header.Filename)
// 		fileBytes, err := io.ReadAll(file)
// 		if err != nil {
// 			continue
// 		}

// 		lowerName := strings.ToLower(filename)
// 		mimeType := header.Header.Get("Content-Type")
// 		finalBytes := fileBytes

// 		// --- Image compression ---
// 		if strings.HasPrefix(mimeType, "image/") ||
// 			strings.HasSuffix(lowerName, ".jpg") || strings.HasSuffix(lowerName, ".jpeg") ||
// 			strings.HasSuffix(lowerName, ".png") {

// 			if qualityStr != "" {
// 				img, format, err := image.Decode(bytes.NewReader(fileBytes))
// 				if err == nil {
// 					buf := new(bytes.Buffer)
// 					switch format {
// 					case "jpeg", "jpg":
// 						jpeg.Encode(buf, img, &jpeg.Options{Quality: quality})
// 					case "png":
// 						png.Encode(buf, img)
// 					default:
// 						buf.Write(fileBytes)
// 					}
// 					finalBytes = buf.Bytes()
// 				}
// 			}
// 		}

// 		// --- Prepare object directory ---
// 		objectDir := filepath.Join(bucketDir, filename)
// 		isUpdate := false
// 		if _, err := os.Stat(objectDir); err == nil {
// 			isUpdate = true
// 			os.RemoveAll(objectDir)
// 		}

// 		os.MkdirAll(objectDir, 0755)

// 		// Save file in UUID folder
// 		uuidDir := filepath.Join(objectDir, uuid.New().String())
// 		os.MkdirAll(uuidDir, 0755)
// 		partPath := filepath.Join(uuidDir, "part.1")
// 		dst, _ := os.Create(partPath)
// 		defer dst.Close()
// 		size, _ := dst.Write(finalBytes)

// 		// --- Metadata ---
// 		etag := fmt.Sprintf("%x", sha256.Sum256([]byte(filename+time.Now().String())))
// 		xl := models.XLMeta{
// 			Version: 1,
// 			Format:  "xl",
// 		}
// 		xl.Stat.Size = int64(size)
// 		xl.Stat.ModTime = time.Now().UTC().Format(time.RFC3339)
// 		xl.Stat.ETag = etag
// 		xl.Stat.Filename = filename
// 		xl.Erasure.Algorithm = "none"
// 		xl.Erasure.Parts = append(xl.Erasure.Parts, struct {
// 			Number int    `json:"number"`
// 			Size   int64  `json:"size"`
// 			ETag   string `json:"etag"`
// 		}{Number: 1, Size: int64(size), ETag: etag})

// 		metaPath := filepath.Join(objectDir, "xl.meta")
// 		metaData, _ := json.MarshalIndent(xl, "", "  ")
// 		os.WriteFile(metaPath, metaData, 0644)

// 		message := "file uploaded successfully"
// 		if isUpdate {
// 			message = "file updated successfully"
// 		}

// 		results = append(results, map[string]interface{}{
// 			"object":   filename,
// 			"size":     size,
// 			"bucket":   bucket,
// 			"message":  message,
// 			"metaFile": metaPath,
// 			"url":      fmt.Sprintf("%s/%s", bucket, filename),
// 		})
// 	}

// 	resp := map[string]interface{}{
// 		"success": true,
// 		"results": results,
// 	}

// 	w.Header().Set("Content-Type", "application/json")
// 	json.NewEncoder(w).Encode(resp)
// }
