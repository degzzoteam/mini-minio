package analytics

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/mux"
)

// =======================
// Bucket Analytics Structures
// =======================
type ObjectSizeCategory string

const (
	Small  ObjectSizeCategory = "small"  // <1MB
	Medium ObjectSizeCategory = "medium" // 1MB-100MB
	Large  ObjectSizeCategory = "large"  // >100MB
)

// type BucketMetrics struct {
// 	BucketName             string            `json:"bucket_name"`
// 	TotalSize              string            `json:"total_size"`
// 	NumberOfObjects        int               `json:"number_of_objects"`
// 	ObjectSizeDistribution map[string]int    `json:"object_size_distribution"`
// 	LastModified           time.Time         `json:"last_modified"`
// 	ReadOps                int               `json:"read_ops"`
// 	WriteOps               int               `json:"write_ops"`
// 	AccessPatterns         map[string]int    `json:"access_patterns"`
// 	VersioningInfo         map[string]int    `json:"versioning_info"`
// 	ReplicationStatus      string            `json:"replication_status"`
// 	ErasureCodingHealth    map[string]string `json:"erasure_coding_health"`
// }

type BucketMetrics struct {
	BucketName             string            `json:"bucket_name"`
	TotalSize              string            `json:"total_size"`
	NumberOfObjects        int               `json:"number_of_objects"`
	ObjectSizeDistribution map[string]int    `json:"object_size_distribution"`
	LastModified           time.Time         `json:"last_modified"`
	ReadOps                int               `json:"read_ops"`
	WriteOps               int               `json:"write_ops"`
	AccessPatterns         map[string]int    `json:"access_patterns"`
	VersioningInfo         map[string]int    `json:"versioning_info"`
	ReplicationStatus      string            `json:"replication_status"`
	ErasureCodingHealth    map[string]string `json:"erasure_coding_health"`

	RawTotalSize int64 `json:"-"` // ADD THIS
}

// Global trackers
var (
	bucketOps   = make(map[string]*BucketMetrics)
	bucketMutex = &sync.Mutex{}
	accessStats = make(map[string]map[string]int) // bucket -> objectPath -> count
)

// =======================
// Increment Ops / Access
// =======================
func IncrementBucketWriteOps(bucket string) {
	bucketMutex.Lock()
	defer bucketMutex.Unlock()
	if m, ok := bucketOps[bucket]; ok {
		m.WriteOps++
	} else {
		bucketOps[bucket] = &BucketMetrics{BucketName: bucket, WriteOps: 1}
	}
}

func IncrementBucketReadOps(bucket, object string) {
	bucketMutex.Lock()
	defer bucketMutex.Unlock()

	if m, ok := bucketOps[bucket]; ok {
		m.ReadOps++
	} else {
		bucketOps[bucket] = &BucketMetrics{BucketName: bucket, ReadOps: 1}
	}

	if _, ok := accessStats[bucket]; !ok {
		accessStats[bucket] = make(map[string]int)
	}
	accessStats[bucket][object]++
}

// =======================
// Human Readable Size
// =======================
func HumanReadableSize(size int64) string {
	const (
		KB = 1 << 10
		MB = 1 << 20
		GB = 1 << 30
		TB = 1 << 40
	)

	switch {
	case size >= TB:
		return fmt.Sprintf("%.2f TB", float64(size)/TB)
	case size >= GB:
		return fmt.Sprintf("%.2f GB", float64(size)/GB)
	case size >= MB:
		return fmt.Sprintf("%.2f MB", float64(size)/MB)
	case size >= KB:
		return fmt.Sprintf("%.2f KB", float64(size)/KB)
	default:
		return fmt.Sprintf("%d B", size)
	}
}

// =======================
// Recursive Scan Function (NEW)
// =======================
func scanMinioObject(filePath string, metrics *BucketMetrics, bucketName string) (int64, error) {

	info, err := os.Stat(filePath)
	if err != nil {
		return 0, nil
	}

	// No folder processing here - handle MinIO object layout:
	//
	// An object in MinIO is:
	// objects/myfolder/myfile.jpg/<uuid>/part.1
	//
	// We must detect the "part.*" file inside final UUID folder

	if !info.IsDir() {
		// Ignore individual files - we only want "part.1" inside a UUID folder
		return 0, nil
	}

	var totalSize int64 = 0

	entries, err := os.ReadDir(filePath)
	if err != nil {
		return 0, nil
	}

	for _, entry := range entries {
		fullPath := filepath.Join(filePath, entry.Name())

		// Detect MinIO object final files
		if entry.IsDir() {
			innerEntries, _ := os.ReadDir(fullPath)
			for _, inner := range innerEntries {

				if strings.HasPrefix(inner.Name(), "part.") {
					partPath := filepath.Join(fullPath, inner.Name())
					partInfo, err := os.Stat(partPath)
					if err != nil {
						continue
					}

					totalSize += partInfo.Size()
					metrics.NumberOfObjects++

					// detect file type
					ext := strings.ToLower(filepath.Ext(filePath))
					switch ext {
					case ".jpg", ".jpeg", ".png", ".gif", ".bmp", ".webp":
						metrics.ObjectSizeDistribution["image"]++
					case ".mp4", ".mkv", ".avi", ".mov", ".flv", ".wmv":
						metrics.ObjectSizeDistribution["video"]++
					case ".mp3", ".wav", ".aac", ".flac", ".ogg", ".m4a":
						metrics.ObjectSizeDistribution["audio"]++
					case ".pdf", ".doc", ".txt", ".docx", ".rtf", ".odt", ".ppt", ".pptx":
						metrics.ObjectSizeDistribution["Document files"]++
					default:
						metrics.ObjectSizeDistribution["other"]++
					}

					// latest modified
					if partInfo.ModTime().After(metrics.LastModified) {
						metrics.LastModified = partInfo.ModTime()
					}

					// access count (MinIO-style hot/cold logic)
					accessCnt := accessStats[bucketName][filePath]
					if accessCnt > 5 {
						metrics.AccessPatterns["hot"]++
					} else {
						metrics.AccessPatterns["cold"]++
					}

					// version count
					metrics.VersioningInfo["versions"]++
				}
			}
		}

		// Recursively scan nested folders
		size, _ := scanMinioObject(fullPath, metrics, bucketName)
		totalSize += size
	}

	return totalSize, nil
}

// =======================
// Calculate Bucket Metrics (FULL RECURSIVE)
// =======================
func CalculateBucketMetrics(bucketPath string) (*BucketMetrics, error) {

	metrics := &BucketMetrics{
		BucketName: bucketPath,
		ObjectSizeDistribution: map[string]int{
			"image":          0,
			"video":          0,
			"audio":          0,
			"Document files": 0,
			"other":          0,
		},
		AccessPatterns:      map[string]int{"hot": 0, "cold": 0},
		VersioningInfo:      map[string]int{"versions": 0},
		ErasureCodingHealth: map[string]string{"status": "healthy"},
		ReplicationStatus:   "none",
	}

	totalSize, _ := scanMinioObject(bucketPath, metrics, filepath.Base(bucketPath))
	metrics.TotalSize = HumanReadableSize(totalSize)

	// Assign read/write ops
	bucketMutex.Lock()
	if m, ok := bucketOps[filepath.Base(bucketPath)]; ok {
		metrics.ReadOps = m.ReadOps
		metrics.WriteOps = m.WriteOps
	}
	bucketMutex.Unlock()

	return metrics, nil
}

// =======================
// HTTP Handler
// =======================
func BucketAnalyticsHandler(w http.ResponseWriter, r *http.Request) {
	bucket := r.URL.Query().Get("bucket")
	if bucket == "" {
		http.Error(w, "bucket query missing", 400)
		return
	}

	bucketPath := filepath.Join("./storage", bucket)

	metrics, err := CalculateBucketMetrics(bucketPath)
	if err != nil {
		http.Error(w, "failed to calculate metrics: "+err.Error(), 500)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(metrics)
}

func BucketAnalyticspathHandler(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)

	bucket := params["bucket"]
	folderPath := params["folderPath"] // nested folders

	if bucket == "" {
		http.Error(w, "bucket missing in path", 400)
		return
	}

	// Construct full path
	var bucketPath string
	if folderPath == "" {
		bucketPath = filepath.Join("./storage", bucket)
	} else {
		bucketPath = filepath.Join("./storage", bucket, folderPath)
	}

	metrics, err := CalculateBucketMetrics(bucketPath)
	if err != nil {
		http.Error(w, "failed to calculate metrics: "+err.Error(), 500)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(metrics)
}
