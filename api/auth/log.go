package auth

import (
	"bytes"
	"encoding/gob"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"sync"
	"time"
)

const (
	LogRootDir  = "config.sys/logs"
	LogMetaFile = LogRootDir + "/xl.meta"
)

type LogEvent struct {
	Time    time.Time `json:"time"`
	Action  string    `json:"action"`
	Bucket  string    `json:"bucket"`
	Object  string    `json:"object,omitempty"`
	Status  string    `json:"status"`
	Message string    `json:"message,omitempty"`
}

var mu sync.Mutex

// EnsureLogDir ensures log directory exists
func EnsureLogDir() error {
	return os.MkdirAll(LogRootDir, 0755)
}

// SaveLog appends a new log event (with pruning + download counting)
func SaveLog(event LogEvent) error {
	mu.Lock()
	defer mu.Unlock()

	if err := EnsureLogDir(); err != nil {
		return err
	}

	// Load existing logs
	logs, _ := LoadAllLogs()

	// Keep only last 7 days
	cutoff := time.Now().AddDate(0, 0, -7)
	var recent []LogEvent
	for _, l := range logs {
		if l.Time.After(cutoff) {
			recent = append(recent, l)
		}
	}

	// 🧩 Special handling for "download" — only update count, not full log
	if event.Action == "download" {
		dateKey := event.Time.Format("2006-01-02")
		found := false

		for i, l := range recent {
			if l.Action == "download-count" && l.Message == dateKey {
				prevCount := 0
				fmt.Sscanf(l.Status, "%d", &prevCount)
				recent[i].Status = fmt.Sprintf("%d", prevCount+1)
				found = true
				break
			}
		}

		if !found {
			recent = append(recent, LogEvent{
				Time:    event.Time,
				Action:  "download-count",
				Message: dateKey,
				Status:  "1",
			})
		}

		// 🚫 Do NOT append the individual download log
	} else {
		recent = append(recent, event)
	}

	// Save back
	var buf bytes.Buffer
	enc := gob.NewEncoder(&buf)
	if err := enc.Encode(recent); err != nil {
		return err
	}
	return os.WriteFile(LogMetaFile, buf.Bytes(), 0600)
}

// LoadAllLogs loads all logs from file
func LoadAllLogs() ([]LogEvent, error) {
	var logs []LogEvent
	data, err := os.ReadFile(LogMetaFile)
	if err != nil {
		if os.IsNotExist(err) {
			return []LogEvent{}, nil
		}
		return nil, err
	}
	if len(data) == 0 {
		return []LogEvent{}, nil
	}
	dec := gob.NewDecoder(bytes.NewReader(data))
	if err := dec.Decode(&logs); err != nil {
		return nil, err
	}
	return logs, nil
}

// ListLogsInReverse returns all non-download-count logs
func ListLogsInReverse() ([]LogEvent, error) {
	all, err := LoadAllLogs()
	if err != nil {
		return nil, err
	}

	var filtered []LogEvent
	for _, l := range all {
		if l.Action != "download-count" {
			filtered = append(filtered, l)
		}
	}

	for i, j := 0, len(filtered)-1; i < j; i, j = i+1, j-1 {
		filtered[i], filtered[j] = filtered[j], filtered[i]
	}

	return filtered, nil
}

// GetDownloadStats returns per-day and total download counts (last 7 days)
func GetDownloadStats() (map[string]int, int, error) {
	all, err := LoadAllLogs()
	if err != nil {
		return nil, 0, err
	}

	stats := make(map[string]int)
	total := 0
	for _, l := range all {
		if l.Action == "download-count" {
			var count int
			fmt.Sscanf(l.Status, "%d", &count)
			stats[l.Message] = count
			total += count
		}
	}
	return stats, total, nil
}

func HandleListLogs(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	logs, err := ListLogsInReverse()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(logs)
}

// HandleDownloadStats handles GET /log/download-stats
func HandleDownloadStats(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	stats, total, err := GetDownloadStats()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(map[string]interface{}{
		"daily": stats,
		"total": total,
	})
}

// HandleLastTwoEventLogs handles GET /log/last-two
// Returns only the last two non-download-count events in reverse order.
func HandleLastTwoEventLogs(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// Load all logs
	all, err := LoadAllLogs()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Filter out download-count logs
	var filtered []LogEvent
	for _, l := range all {
		if l.Action != "download-count" {
			filtered = append(filtered, l)
		}
	}

	// If less than 2 logs, just return all
	if len(filtered) <= 2 {
		json.NewEncoder(w).Encode(filtered)
		return
	}

	// Get last 2 logs only (latest at the end)
	lastTwo := filtered[len(filtered)-2:]

	// Reverse to show newest first
	for i, j := 0, len(lastTwo)-1; i < j; i, j = i+1, j-1 {
		lastTwo[i], lastTwo[j] = lastTwo[j], lastTwo[i]
	}

	json.NewEncoder(w).Encode(lastTwo)
}
