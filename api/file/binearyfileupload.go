// package file

// import (
// 	"S3_SERVER/api/analytics"
// 	"bytes"
// 	"crypto/sha256"
// 	"encoding/json"
// 	"fmt"
// 	"image"
// 	"image/jpeg"
// 	"io"
// 	"net/http"
// 	"os"
// 	"os/exec"
// 	"path/filepath"
// 	"runtime"
// 	"strconv"
// 	"strings"
// 	"time"

// 	"github.com/google/uuid"
// 	"github.com/gorilla/mux"
// )

// // Compress image to target KB or percentage
// func compressImageToTarget(fileBytes []byte, targetKB int, percent float64) ([]byte, error) {
// 	img, _, err := image.Decode(bytes.NewReader(fileBytes))
// 	if err != nil {
// 		return nil, err
// 	}

// 	// If percent is given, calculate targetKB
// 	if percent > 0 {
// 		targetKB = int(float64(len(fileBytes)) * (percent / 100) / 1024)
// 		if targetKB < 1 {
// 			targetKB = 1
// 		}
// 	}

// 	var buf bytes.Buffer
// 	quality := 90
// 	for quality > 10 {
// 		buf.Reset()
// 		err = jpeg.Encode(&buf, img, &jpeg.Options{Quality: quality})
// 		if err != nil {
// 			return nil, err
// 		}
// 		if buf.Len() <= targetKB*1024 {
// 			break
// 		}
// 		quality -= 5 // smaller steps for better accuracy
// 	}

// 	return buf.Bytes(), nil
// }

// // Compress video/audio using ffmpeg, by KB or percentage
// func compressVideoToTarget(srcPath, dstPath string, targetKB int, percent float64) error {
// 	if _, err := os.Stat(srcPath); os.IsNotExist(err) {
// 		return fmt.Errorf("source file not found: %s", srcPath)
// 	}

// 	var ffmpegPath string
// 	if runtime.GOOS == "windows" {
// 		ffmpegPath = `C:\ffmpeg\ffmpeg-2025-11-10-git-133a0bcb13-full_build\ffmpeg-2025-11-10-git-133a0bcb13-full_build\bin\ffmpeg.exe`
// 	} else {
// 		ffmpegPath = "ffmpeg" // Linux
// 	}

// 	var cmd *exec.Cmd

// 	if targetKB > 0 {
// 		// approximate bitrate in kbps
// 		bitrate := targetKB * 8 / 1024
// 		cmd = exec.Command(ffmpegPath, "-y", "-i", srcPath, "-b:v", fmt.Sprintf("%dk", bitrate), dstPath)
// 	} else if percent > 0 {
// 		// ffmpeg does not accept percentage directly; scale bitrate based on original file size
// 		info, _ := os.Stat(srcPath)
// 		originalSizeKB := info.Size() / 1024
// 		targetSizeKB := int(float64(originalSizeKB) * (percent / 100))
// 		bitrate := targetSizeKB * 8 / 1 // rough kbps
// 		cmd = exec.Command(ffmpegPath, "-y", "-i", srcPath, "-b:v", fmt.Sprintf("%dk", bitrate), dstPath)
// 	} else {
// 		// no compression
// 		cmd = exec.Command(ffmpegPath, "-y", "-i", srcPath, "-c", "copy", dstPath)
// 	}

// 	var stderr bytes.Buffer
// 	cmd.Stderr = &stderr
// 	cmd.Stdout = &stderr

// 	err := cmd.Run()
// 	if err != nil {
// 		return fmt.Errorf("video/audio compression failed: %v | ffmpeg output: %s", err, stderr.String())
// 	}

// 	return nil
// }

// // UploadHandlerBinPro handles image/video/audio uploads with optional compression
// func UploadHandlerBinPro(w http.ResponseWriter, r *http.Request) {
// 	bucket := mux.Vars(r)["bucket"]
// 	objectName := mux.Vars(r)["object"]
// 	targetSizeStr := r.URL.Query().Get("size") // e.g., 100kb or 50%
// 	var targetKB int
// 	var percent float64
// 	println("size", targetSizeStr)
// 	// --- Read uploaded file first ---
// 	fileBytes, err := io.ReadAll(r.Body)
// 	if err != nil {
// 		JsonResponse(w, JsonDataResponse{Success: false, Message: "Failed to read file: " + err.Error()}, http.StatusInternalServerError)
// 		return
// 	}
// 	defer r.Body.Close()

// 	// --- Parse target size now ---
// 	if targetSizeStr != "" {
// 		targetSizeStr = strings.ToLower(targetSizeStr)
// 		if strings.HasSuffix(targetSizeStr, "kb") {
// 			fmt.Sscanf(targetSizeStr, "%dkb", &targetKB)
// 		} else if strings.HasSuffix(targetSizeStr, "%") {
// 			percentStr := strings.TrimSuffix(targetSizeStr, "%")
// 			p, err := strconv.ParseFloat(percentStr, 64)
// 			if err == nil {
// 				percent = p
// 			}
// 		}
// 	}

// 	if bucket == "" || objectName == "" {
// 		JsonResponse(w, JsonDataResponse{Success: false, Message: "Bucket and object name required"}, http.StatusBadRequest)
// 		return
// 	}

// 	bucketDir := filepath.Join(StoragePath, bucket)
// 	if info, err := os.Stat(bucketDir); os.IsNotExist(err) || !info.IsDir() {
// 		JsonResponse(w, JsonDataResponse{Success: false, Message: fmt.Sprintf("Bucket '%s' not found", bucket)}, http.StatusBadRequest)
// 		return
// 	}

// 	mimeType := http.DetectContentType(fileBytes)
// 	finalName := objectName
// 	finalBytes := fileBytes

// 	// --- Compress if targetKB or percent is given ---
// 	if targetKB > 0 || percent > 0 {
// 		if strings.HasPrefix(mimeType, "image/") {
// 			finalBytes, err = compressImageToTarget(fileBytes, targetKB, percent)
// 			if err != nil {
// 				JsonResponse(w, JsonDataResponse{Success: false, Message: "Image compression failed: " + err.Error()}, http.StatusInternalServerError)
// 				return
// 			}
// 		} else if strings.HasPrefix(mimeType, "video/") || strings.HasPrefix(mimeType, "audio/") {
// 			tmpPath := filepath.Join(os.TempDir(), uuid.New().String()+filepath.Ext(finalName))
// 			os.WriteFile(tmpPath, fileBytes, 0644)
// 			dstPath := filepath.Join(os.TempDir(), uuid.New().String()+filepath.Ext(finalName))
// 			err = compressVideoToTarget(tmpPath, dstPath, targetKB, percent)
// 			if err != nil {
// 				JsonResponse(w, JsonDataResponse{Success: false, Message: "Video/Audio compression failed: " + err.Error()}, http.StatusInternalServerError)
// 				return
// 			}
// 			finalBytes, _ = os.ReadFile(dstPath)
// 			os.Remove(tmpPath)
// 			os.Remove(dstPath)
// 		}
// 	}

// 	// --- Save file ---
// 	objectDir := filepath.Join(bucketDir, finalName)
// 	isUpdate := false
// 	if _, err := os.Stat(objectDir); err == nil {
// 		isUpdate = true
// 		os.RemoveAll(objectDir)
// 	}
// 	os.MkdirAll(objectDir, 0755)

// 	uuidDir := filepath.Join(objectDir, uuid.New().String())
// 	os.MkdirAll(uuidDir, 0755)
// 	partPath := filepath.Join(uuidDir, "part.1")

// 	dst, err := os.Create(partPath)
// 	if err != nil {
// 		JsonResponse(w, JsonDataResponse{Success: false, Message: "Failed to save file: " + err.Error()}, http.StatusInternalServerError)
// 		return
// 	}
// 	defer dst.Close()

// 	size, err := dst.Write(finalBytes)
// 	if err != nil {
// 		JsonResponse(w, JsonDataResponse{Success: false, Message: "Failed to write file: " + err.Error()}, http.StatusInternalServerError)
// 		return
// 	}

// 	// --- Metadata ---
// 	etag := fmt.Sprintf("%x", sha256.Sum256([]byte(finalName+time.Now().String())))
// 	var xl XLMeta
// 	xl.Version = 1
// 	xl.Format = "xl"
// 	xl.Stat.Size = int64(size)
// 	xl.Stat.ModTime = time.Now().UTC().Format(time.RFC3339)
// 	xl.Stat.ETag = etag
// 	xl.Stat.Filename = finalName
// 	xl.Erasure.Algorithm = "none"
// 	xl.Erasure.Parts = append(xl.Erasure.Parts, struct {
// 		Number int    `json:"number"`
// 		Size   int64  `json:"size"`
// 		ETag   string `json:"etag"`
// 	}{
// 		Number: 1,
// 		Size:   int64(size),
// 		ETag:   etag,
// 	})

// 	metaPath := filepath.Join(objectDir, "xl.meta")
// 	metaData, _ := json.MarshalIndent(xl, "", "  ")
// 	os.WriteFile(metaPath, metaData, 0644)

// 	analytics.IncrementBucketWriteOps(bucket)

// 	message := "file uploaded successfully"
// 	if isUpdate {
// 		message = "file updated successfully"
// 	}

// 	resp := map[string]interface{}{
// 		"success":  true,
// 		"message":  message,
// 		"bucket":   bucket,
// 		"object":   finalName,
// 		"mime":     mimeType,
// 		"size":     size,
// 		"url":      fmt.Sprintf("%s/%s", bucket, finalName),
// 		"metaFile": metaPath,
// 	}

// 	w.Header().Set("Content-Type", "application/json")
// 	json.NewEncoder(w).Encode(resp)
// }

package file

import (
	"S3_SERVER/api/analytics"
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"image"
	"image/jpeg"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

// Compress image to target KB or percentage
func compressImageToTarget(fileBytes []byte, targetKB int, percent float64) ([]byte, error) {
	img, _, err := image.Decode(bytes.NewReader(fileBytes))
	if err != nil {
		return nil, err
	}

	// If percent is given, calculate targetKB
	if percent > 0 {
		targetKB = int(float64(len(fileBytes)) * (percent / 100) / 1024)
		if targetKB < 1 {
			targetKB = 1
		}
	}

	var buf bytes.Buffer
	quality := 90
	for quality > 10 {
		buf.Reset()
		err = jpeg.Encode(&buf, img, &jpeg.Options{Quality: quality})
		if err != nil {
			return nil, err
		}
		if buf.Len() <= targetKB*1024 {
			break
		}
		quality -= 5 // smaller steps for better accuracy
	}

	return buf.Bytes(), nil
}

func compressVideoToTarget(srcPath, dstPath string, targetKB int, percent float64) error {
	if _, err := os.Stat(srcPath); os.IsNotExist(err) {
		return fmt.Errorf("source file not found: %s", srcPath)
	}

	var ffmpegPath string
	if runtime.GOOS == "windows" {
		ffmpegPath = `C:\ffmpeg\ffmpeg-2025-11-10-git-133a0bcb13-full_build\ffmpeg-2025-11-10-git-133a0bcb13-full_build\bin\ffmpeg.exe`
	} else {
		ffmpegPath = "ffmpeg" // Linux
	}

	// Get video duration in seconds
	cmdDuration := exec.Command(ffmpegPath, "-i", srcPath)
	stderr := &bytes.Buffer{}
	cmdDuration.Stdout = stderr
	cmdDuration.Stderr = stderr
	cmdDuration.Run()

	output := stderr.String()
	var duration float64
	fmt.Sscanf(output, "%*s Duration: %f", &duration) // crude, we'll refine below

	// Better: parse duration from ffmpeg output
	lines := strings.Split(output, "\n")
	for _, line := range lines {
		if strings.Contains(line, "Duration:") {
			var h, m, s float64
			fmt.Sscanf(line, "  Duration: %f:%f:%f", &h, &m, &s)
			duration = h*3600 + m*60 + s
			break
		}
	}
	if duration == 0 {
		duration = 10 // fallback 10 sec
	}

	// Calculate target bitrate
	var bitrate string
	if targetKB > 0 {
		bitrateVal := targetKB * 8 / int(duration) // kbps
		bitrate = fmt.Sprintf("%dk", bitrateVal)
	} else if percent > 0 {
		info, _ := os.Stat(srcPath)
		originalSizeKB := info.Size() / 1024
		targetSizeKB := int(float64(originalSizeKB) * (percent / 100))
		bitrateVal := targetSizeKB * 8 / int(duration)
		bitrate = fmt.Sprintf("%dk", bitrateVal)
	} else {
		bitrate = "" // copy
	}

	var cmd *exec.Cmd
	if bitrate != "" {
		cmd = exec.Command(ffmpegPath, "-y", "-i", srcPath, "-b:v", bitrate, "-bufsize", bitrate, dstPath)
	} else {
		cmd = exec.Command(ffmpegPath, "-y", "-i", srcPath, "-c", "copy", dstPath)
	}

	var cmdErr bytes.Buffer
	cmd.Stderr = &cmdErr
	cmd.Stdout = &cmdErr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("video/audio compression failed: %v | ffmpeg output: %s", err, cmdErr.String())
	}

	return nil
}

// UploadHandlerBinPro handles image/video/audio uploads with optional compression
func UploadHandlerBinPro(w http.ResponseWriter, r *http.Request) {
	bucket := mux.Vars(r)["bucket"]
	objectName := mux.Vars(r)["object"]

	// Separate query params
	sizeStr := r.URL.Query().Get("size")       // e.g., 100KB
	percentStr := r.URL.Query().Get("percent") // e.g., 20, 30

	var targetKB int
	var percent float64

	// --- Read uploaded file first ---
	fileBytes, err := io.ReadAll(r.Body)
	if err != nil {
		JsonResponse(w, JsonDataResponse{Success: false, Message: "Failed to read file: " + err.Error()}, http.StatusInternalServerError)
		return
	}
	defer r.Body.Close()

	// --- Parse size (KB) ---
	if sizeStr != "" {
		sizeStr = strings.ToLower(sizeStr)
		if strings.HasSuffix(sizeStr, "kb") {
			fmt.Sscanf(sizeStr, "%dkb", &targetKB)
		}
	}

	// --- Parse percent ---
	if percentStr != "" {
		p, err := strconv.ParseFloat(percentStr, 64)
		if err == nil {
			percent = p
		}
	}

	if bucket == "" || objectName == "" {
		JsonResponse(w, JsonDataResponse{Success: false, Message: "Bucket and object name required"}, http.StatusBadRequest)
		return
	}

	bucketDir := filepath.Join(StoragePath, bucket)
	if info, err := os.Stat(bucketDir); os.IsNotExist(err) || !info.IsDir() {
		JsonResponse(w, JsonDataResponse{Success: false, Message: fmt.Sprintf("Bucket '%s' not found", bucket)}, http.StatusBadRequest)
		return
	}

	mimeType := http.DetectContentType(fileBytes)
	finalName := objectName
	finalBytes := fileBytes

	// --- Compress if targetKB or percent is given ---
	if targetKB > 0 || percent > 0 {
		if strings.HasPrefix(mimeType, "image/") {
			finalBytes, err = compressImageToTarget(fileBytes, targetKB, percent)
			if err != nil {
				JsonResponse(w, JsonDataResponse{Success: false, Message: "Image compression failed: " + err.Error()}, http.StatusInternalServerError)
				return
			}
		} else if strings.HasPrefix(mimeType, "video/") || strings.HasPrefix(mimeType, "audio/") {
			tmpPath := filepath.Join(os.TempDir(), uuid.New().String()+filepath.Ext(finalName))
			os.WriteFile(tmpPath, fileBytes, 0644)
			dstPath := filepath.Join(os.TempDir(), uuid.New().String()+filepath.Ext(finalName))
			err = compressVideoToTarget(tmpPath, dstPath, targetKB, percent)
			if err != nil {
				JsonResponse(w, JsonDataResponse{Success: false, Message: "Video/Audio compression failed: " + err.Error()}, http.StatusInternalServerError)
				return
			}
			finalBytes, _ = os.ReadFile(dstPath)
			os.Remove(tmpPath)
			os.Remove(dstPath)
		}
	}

	// --- Save file (same as your existing code) ---
	objectDir := filepath.Join(bucketDir, finalName)
	isUpdate := false
	if _, err := os.Stat(objectDir); err == nil {
		isUpdate = true
		os.RemoveAll(objectDir)
	}
	os.MkdirAll(objectDir, 0755)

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

	// --- Metadata ---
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
	}{
		Number: 1,
		Size:   int64(size),
		ETag:   etag,
	})

	metaPath := filepath.Join(objectDir, "xl.meta")
	metaData, _ := json.MarshalIndent(xl, "", "  ")
	os.WriteFile(metaPath, metaData, 0644)

	analytics.IncrementBucketWriteOps(bucket)

	message := "file uploaded successfully"
	if isUpdate {
		message = "file updated successfully"
	}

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
