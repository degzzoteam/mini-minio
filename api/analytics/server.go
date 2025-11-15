package analytics

import (
	"encoding/json"
	"net/http"
	"sync"
)

// ==========================
// Global Metrics
// ==========================
var (
	totalUploads      int64
	totalDownloads    int64
	totalDeletedFiles int64
	mutex             sync.Mutex
)

// ==========================
// Metric Increment Functions
// ==========================

// IncrementUpload increases upload counter
func IncrementUpload() {
	mutex.Lock()
	defer mutex.Unlock()
	totalUploads++
}

// IncrementDownload increases download/view counter
func IncrementDownload() {
	mutex.Lock()
	defer mutex.Unlock()
	totalDownloads++
}

// IncrementDeletedFile increases deleted file counter
func IncrementDeletedFile() {
	mutex.Lock()
	defer mutex.Unlock()
	totalDeletedFiles++
}

// ==========================
// Analytics Handler
// ==========================

// ServerAnalyticsHandler returns the current metrics
func ServerAnalyticsHandlers(w http.ResponseWriter, r *http.Request) {
	mutex.Lock()
	data := map[string]interface{}{
		"TotalUploads":      totalUploads,
		"TotalDownloads":    totalDownloads,
		"TotalDeletedFiles": totalDeletedFiles,
	}
	mutex.Unlock()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}
