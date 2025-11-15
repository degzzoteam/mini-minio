package analytics

import (
	"S3_SERVER/api/auth"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/gorilla/mux"
	"github.com/shirou/gopsutil/disk"
	gopsmem "github.com/shirou/gopsutil/v3/mem"
)

// =======================
// Structures
// =======================
type ServerMetrics struct {
	CPUUsage          float64 `json:"cpu_usage"`
	MemoryUsage       string  `json:"memory_usage"`
	MemoryTotal       string  `json:"memory_total"`
	MemoryAvailable   string
	DiskUsage         map[string]string         `json:"disk_usage"`
	DiskFree          map[string]string         `json:"disk_free"`
	Uptime            string                    `json:"uptime"`
	GoroutineCount    int                       `json:"goroutine_count"`
	NumberOfBuckets   int                       `json:"number_of_buckets"`
	BucketDetails     map[string]*BucketSummary `json:"bucket_details"`
	TotalStorageUsage string                    `json:"total_storage_usage"`
	TotalDisk         string                    `json:"total_disk"`
	Licenses          []auth.StorageLicense     `json:"licenses"`
	InternetUpload    string                    `json:"internet_upload"`
	InternetDownload  string                    `json:"internet_download"`
}

type BucketSummary struct {
	Bucket                 string         `json:"bucket_name"`
	TotalSize              string         `json:"total_size"`
	NumberOfObjects        int            `json:"number_of_objects"`
	ObjectSizeDistribution map[string]int `json:"object_size_distribution"`
	RawTotalSize           int64          `json:"-"` // internal
}

func ConvertToBucketSummary(m *BucketMetrics) *BucketSummary {
	return &BucketSummary{
		Bucket:                 filepath.Base(m.BucketName),
		TotalSize:              m.TotalSize,
		NumberOfObjects:        m.NumberOfObjects,
		ObjectSizeDistribution: m.ObjectSizeDistribution,
		RawTotalSize:           m.RawTotalSize, // You must add this to BucketMetrics
	}
}

func HumanReadableSizeram(bytes uint64) string {
	const (
		_          = iota
		KB float64 = 1 << (10 * iota)
		MB
		GB
		TB
	)

	b := float64(bytes)

	switch {
	case b >= TB:
		return fmt.Sprintf("%.2f TB", b/TB)
	case b >= GB:
		return fmt.Sprintf("%.2f GB", b/GB)
	case b >= MB:
		return fmt.Sprintf("%.2f MB", b/MB)
	case b >= KB:
		return fmt.Sprintf("%.2f KB", b/KB)
	default:
		return fmt.Sprintf("%d B", bytes)
	}
}

// ----------------------------
// Raw bucket metrics
// ----------------------------

func CalculateBucketMetricsRaw(bucketPath string) (*BucketMetrics, error) {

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

// ----------------------------
// Server metrics with bucket info
// ----------------------------
var serverStartTime = time.Now()

// func GetServerMetricsWithBuckets(storagePath string) *ServerMetrics {
// 	var mem runtime.MemStats
// 	runtime.ReadMemStats(&mem)

// 	diskUsage := make(map[string]string)
// 	diskFree := make(map[string]string)

// 	entries, _ := os.ReadDir(storagePath)

// 	bucketDetails := make(map[string]*BucketSummary)
// 	var totalStorage int64

// 	for _, entry := range entries {
// 		if entry.IsDir() {
// 			bucketPath := filepath.Join(storagePath, entry.Name())
// 			metrics, _ := CalculateBucketMetricsRaw(bucketPath)
// 			summary := ConvertToBucketSummary(metrics)
// 			bucketDetails[entry.Name()] = summary
// 			totalStorage += summary.RawTotalSize
// 		}
// 	}

// 	// Fetch all licenses
// 	allLicenses, err := auth.ListLicenses()
// 	if err != nil {
// 		fmt.Printf("[WARN] Failed to list licenses: %v\n", err)
// 		allLicenses = []auth.StorageLicense{}
// 	}

// 	// Read active license
// 	license, err := auth.ReadActiveLicense()
// 	if err != nil {
// 		return &ServerMetrics{
// 			CPUUsage:          0.0,
// 			MemoryUsage:       HumanReadableSize(int64(mem.Alloc)),
// 			MemoryTotal:       HumanReadableSize(int64(mem.Sys)),
// 			MemoryAvailable:   HumanReadableSize(int64(mem.Sys - mem.Alloc)), // ✅ Add available memory
// 			DiskUsage:         diskUsage,
// 			DiskFree:          diskFree,
// 			Uptime:            time.Since(serverStartTime).String(),
// 			GoroutineCount:    runtime.NumGoroutine(),
// 			NumberOfBuckets:   len(bucketDetails),
// 			BucketDetails:     bucketDetails,
// 			TotalStorageUsage: HumanReadableSize(totalStorage),
// 			TotalDisk:         "0",
// 			Licenses:          allLicenses,
// 		}
// 	}

// 	// License-based disk calculation
// 	used := auth.GetCurrentStorageUsage(storagePath)
// 	var free int64
// 	if license.LimitGB < 0 {
// 		free = -1
// 	} else {
// 		limitBytes := license.LimitGB * 1024 * 1024 * 1024
// 		free = limitBytes - used
// 		if free < 0 {
// 			free = 0
// 		}
// 	}

// 	diskUsage[storagePath] = HumanReadableSize(used)
// 	if free == -1 {
// 		diskFree[storagePath] = "Unlimited"
// 	} else {
// 		diskFree[storagePath] = HumanReadableSize(free)
// 	}

// 	var totalDisk string
// 	if license.LimitGB < 0 {
// 		totalDisk = "Unlimited"
// 	} else {
// 		totalDisk = fmt.Sprintf("%d GB", license.LimitGB)
// 	}

// 	vmStat, err := gopsmem.VirtualMemory()
// 	if err != nil {
// 		fmt.Println("Failed to get RAM info:", err)
// 	}

// 	return &ServerMetrics{
// 		CPUUsage:          0.0,
// 		MemoryUsage:       HumanReadableSize(int64(mem.Alloc)),
// 		MemoryTotal:       HumanReadableSize(int64(mem.Sys)),
// 		MemoryAvailable:   HumanReadableSizeram(vmStat.Total),
// 		DiskUsage:         diskUsage,
// 		DiskFree:          diskFree,
// 		Uptime:            time.Since(serverStartTime).String(),
// 		GoroutineCount:    runtime.NumGoroutine(),
// 		NumberOfBuckets:   len(bucketDetails),
// 		BucketDetails:     bucketDetails,
// 		TotalStorageUsage: HumanReadableSize(totalStorage),
// 		TotalDisk:         totalDisk,
// 		Licenses:          allLicenses,
// 	}
// }

func GetServerMetricsWithBuckets(storagePath string) *ServerMetrics {
	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)

	diskUsage := make(map[string]string)
	diskFree := make(map[string]string)

	// Get actual disk usage for the storagePath
	usageStat, err := disk.Usage(storagePath)
	if err != nil {
		fmt.Println("Failed to get disk usage:", err)
		usageStat = &disk.UsageStat{} // fallback
	}

	diskUsage[storagePath] = HumanReadableSize(int64(usageStat.Used))
	diskFree[storagePath] = HumanReadableSize(int64(usageStat.Free))
	totalDisk := HumanReadableSize(int64(usageStat.Total))

	// -------------------- Bucket Metrics --------------------
	entries, _ := os.ReadDir(storagePath)
	bucketDetails := make(map[string]*BucketSummary)
	var totalStorage int64

	for _, entry := range entries {
		if entry.IsDir() {
			bucketPath := filepath.Join(storagePath, entry.Name())
			metrics, _ := CalculateBucketMetricsRaw(bucketPath)
			summary := ConvertToBucketSummary(metrics)
			bucketDetails[entry.Name()] = summary
			totalStorage += summary.RawTotalSize
		}
	}

	// Fetch licenses
	allLicenses, err := auth.ListLicenses()
	if err != nil {
		fmt.Printf("[WARN] Failed to list licenses: %v\n", err)
		allLicenses = []auth.StorageLicense{}
	}

	// -------------------- RAM Info --------------------
	vmStat, err := gopsmem.VirtualMemory()
	if err != nil {
		fmt.Println("Failed to get RAM info:", err)
	}

	return &ServerMetrics{
		CPUUsage:          0.0,
		MemoryUsage:       HumanReadableSize(int64(mem.Alloc)),
		MemoryTotal:       HumanReadableSize(int64(mem.Sys)),
		MemoryAvailable:   HumanReadableSize(int64(vmStat.Available)),
		DiskUsage:         diskUsage,
		DiskFree:          diskFree,
		TotalDisk:         totalDisk,
		Uptime:            time.Since(serverStartTime).String(),
		GoroutineCount:    runtime.NumGoroutine(),
		NumberOfBuckets:   len(bucketDetails),
		BucketDetails:     bucketDetails,
		TotalStorageUsage: HumanReadableSize(totalStorage),
		Licenses:          allLicenses,
	}
}

// GetBucketSummary returns the summary for a single bucket
func GetBucketSummary(storagePath, bucketName string) (*BucketSummary, error) {
	bucketPath := filepath.Join(storagePath, bucketName)

	// Check if bucket exists
	info, err := os.Stat(bucketPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("bucket %s does not exist", bucketName)
		}
		return nil, fmt.Errorf("failed to access bucket %s: %v", bucketName, err)
	}

	if !info.IsDir() {
		return nil, fmt.Errorf("%s is not a directory", bucketPath)
	}

	// Calculate metrics
	metrics, err := CalculateBucketMetricsRaw(bucketPath)
	if err != nil {
		return nil, fmt.Errorf("failed to calculate metrics for bucket %s: %v", bucketName, err)
	}

	summary := ConvertToBucketSummary(metrics)
	return summary, nil
}

// ----------------------------
// HTTP Handler
// ----------------------------
func ServerAnalyticsHandler(w http.ResponseWriter, r *http.Request) {
	metrics := GetServerMetricsWithBuckets("./storage")
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(metrics)
}

func BucketSummaryAnalyticsHandler(w http.ResponseWriter, r *http.Request) {
	// Get bucket name from query parameter or URL param
	bucketName := mux.Vars(r)["bucket"]
	if bucketName == "" {
		http.Error(w, "Bucket name is required", http.StatusBadRequest)
		return
	}

	summary, err := GetBucketSummary("./storage", bucketName)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(summary)
}
