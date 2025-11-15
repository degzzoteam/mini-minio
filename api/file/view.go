package file

import (
	"S3_SERVER/api/auth"
	"S3_SERVER/models"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/mux"
)

func ViewHandler(w http.ResponseWriter, r *http.Request) {
	bucket := mux.Vars(r)["bucket"]
	object := mux.Vars(r)["object"]

	if bucket == "" || object == "" {
		http.Error(w, "Bucket and object required", http.StatusBadRequest)
		return
	}

	objectDir := filepath.Join(StoragePath, bucket, object)

	// Read xl.meta
	metaPath := filepath.Join(objectDir, "xl.meta")
	metaBytes, err := os.ReadFile(metaPath)
	if err != nil {
		http.Error(w, "Failed to read metadata: "+err.Error(), http.StatusInternalServerError)
		return
	}

	var xl models.XLMeta
	if err := json.Unmarshal(metaBytes, &xl); err != nil {
		http.Error(w, "Failed to parse metadata: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Find the shard folder dynamically
	dirs, err := os.ReadDir(objectDir)
	if err != nil {
		http.Error(w, "Failed to read object directory: "+err.Error(), http.StatusInternalServerError)
		return
	}

	var shardDir string
	for _, d := range dirs {
		if d.IsDir() && d.Name() != "" && d.Name() != "xl.meta" {
			shardDir = d.Name()
			break
		}
	}
	if shardDir == "" {
		http.Error(w, "Shard folder not found", http.StatusInternalServerError)
		return
	}

	partPath := filepath.Join(objectDir, shardDir, "part.1")
	file, err := os.Open(partPath)
	if err != nil {
		http.Error(w, "Failed to open file: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer file.Close()

	// Set content type based on file extension
	ext := strings.ToLower(filepath.Ext(xl.Stat.Filename))
	switch ext {
	case ".jpg", ".jpeg":
		w.Header().Set("Content-Type", "image/jpeg")
	case ".png":
		w.Header().Set("Content-Type", "image/png")
	case ".gif":
		w.Header().Set("Content-Type", "image/gif")
	case ".mp4":
		w.Header().Set("Content-Type", "video/mp4")
	case ".webm":
		w.Header().Set("Content-Type", "video/webm")
	case ".ogg":
		w.Header().Set("Content-Type", "video/ogg")
	case ".mp3":
		w.Header().Set("Content-Type", "audio/mpeg")
	default:
		w.Header().Set("Content-Type", "application/octet-stream")
	}

	// Stream the file
	io.Copy(w, file)
}

func DownloadHandler(w http.ResponseWriter, r *http.Request) {
	bucket := mux.Vars(r)["bucket"]
	object := mux.Vars(r)["object"]

	if bucket == "" || object == "" {
		http.Error(w, "Bucket and object required", http.StatusBadRequest)
		return
	}

	objectDir := filepath.Join(StoragePath, bucket, object)

	// Read xl.meta
	metaPath := filepath.Join(objectDir, "xl.meta")
	metaBytes, err := os.ReadFile(metaPath)
	if err != nil {
		http.Error(w, "Failed to read metadata: "+err.Error(), http.StatusInternalServerError)
		return
	}

	var xl models.XLMeta
	if err := json.Unmarshal(metaBytes, &xl); err != nil {
		http.Error(w, "Failed to parse metadata: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Find the shard folder dynamically
	dirs, err := os.ReadDir(objectDir)
	if err != nil {
		http.Error(w, "Failed to read object directory: "+err.Error(), http.StatusInternalServerError)
		return
	}

	var shardDir string
	for _, d := range dirs {
		if d.IsDir() && d.Name() != "" && d.Name() != "xl.meta" {
			shardDir = d.Name()
			break
		}
	}
	if shardDir == "" {
		http.Error(w, "Shard folder not found", http.StatusInternalServerError)
		return
	}

	partPath := filepath.Join(objectDir, shardDir, "part.1")
	file, err := os.Open(partPath)
	if err != nil {
		http.Error(w, "Failed to open file: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer file.Close()

	w.Header().Set("Content-Disposition", "attachment; filename=\""+xl.Stat.Filename+"\"")
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Length", strconv.FormatInt(xl.Stat.Size, 10))

	// Stream the file
	io.Copy(w, file)
}

func ApiDownloadHandler(w http.ResponseWriter, r *http.Request) {
	bucket := mux.Vars(r)["bucket"]
	object := mux.Vars(r)["object"]

	if bucket == "" || object == "" {
		http.Error(w, "Bucket and object required", http.StatusBadRequest)
		return
	}

	objectDir := filepath.Join(StoragePath, bucket, object)

	// Read xl.meta
	metaPath := filepath.Join(objectDir, "xl.meta")
	metaBytes, err := os.ReadFile(metaPath)
	if err != nil {
		http.Error(w, "Failed to read metadata: "+err.Error(), http.StatusInternalServerError)
		return
	}

	var xl models.XLMeta
	if err := json.Unmarshal(metaBytes, &xl); err != nil {
		http.Error(w, "Failed to parse metadata: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Find the shard folder dynamically
	dirs, err := os.ReadDir(objectDir)
	if err != nil {
		http.Error(w, "Failed to read object directory: "+err.Error(), http.StatusInternalServerError)
		return
	}

	var shardDir string
	for _, d := range dirs {
		if d.IsDir() && d.Name() != "" && d.Name() != "xl.meta" {
			shardDir = d.Name()
			break
		}
	}
	if shardDir == "" {
		http.Error(w, "Shard folder not found", http.StatusInternalServerError)
		return
	}
	auth.SaveLog(auth.LogEvent{
		Time:    time.Now(),
		Action:  "download",
		Bucket:  bucket,
		Object:  object,
		Status:  "success",
		Message: "File downloaded",
	})

	partPath := filepath.Join(objectDir, shardDir, "part.1")
	file, err := os.Open(partPath)
	if err != nil {
		http.Error(w, "Failed to open file: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer file.Close()

	w.Header().Set("Content-Disposition", "attachment; filename=\""+xl.Stat.Filename+"\"")
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Length", strconv.FormatInt(xl.Stat.Size, 10))

	// Stream the file
	io.Copy(w, file)
}
