package file

import (
	"S3_SERVER/api/auth"
	"encoding/json"

	// "fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gorilla/mux"
)

// ---------------------------------------------------
// MAIN DELETE HANDLER
// ---------------------------------------------------

func StartOrphanCleanupxxxxxxxxxxxxxx(interval time.Duration) {
	go func() {
		for {
			println("Running StartOrphanCleanup...")

			time.Sleep(interval)

			// List all bucket folders
			buckets, err := os.ReadDir(StoragePath)
			if err != nil {
				continue
			}

			for _, bucket := range buckets {
				if !bucket.IsDir() {
					continue
				}
				bucketPath := filepath.Join(StoragePath, bucket.Name())

				// List all object folders inside the bucket
				objects, err := os.ReadDir(bucketPath)
				if err != nil {
					continue
				}

				for _, obj := range objects {
					if !obj.IsDir() {
						continue
					}

					objectPath := filepath.Join(bucketPath, obj.Name())
					metaPath := filepath.Join(objectPath, "xl.meta")

					// Only delete folders that were automatically created (contain part.N or xl.meta)
					hasParts := false
					filepath.Walk(objectPath, func(p string, info os.FileInfo, err error) error {
						if err != nil {
							return nil
						}
						if !info.IsDir() && strings.HasPrefix(info.Name(), "part.") {
							hasParts = true
						}
						return nil
					})

					if _, err := os.Stat(metaPath); os.IsNotExist(err) && hasParts {
						// Delete the object folder
						_ = os.RemoveAll(objectPath)
						println("Deleted orphan object folder:", objectPath)
					}
				}
			}
		}
	}()
}

func cleanupOrphans() {
	// fmt.Println("Running orphan cleanup...")

	buckets, err := os.ReadDir(StoragePath)
	if err != nil {
		return
	}

	for _, bucket := range buckets {
		if !bucket.IsDir() {
			continue
		}
		bucketPath := filepath.Join(StoragePath, bucket.Name())

		objects, err := os.ReadDir(bucketPath)
		if err != nil {
			continue
		}

		for _, obj := range objects {
			if !obj.IsDir() {
				continue
			}

			objectPath := filepath.Join(bucketPath, obj.Name())
			metaPath := filepath.Join(objectPath, "xl.meta")

			hasParts := false
			filepath.Walk(objectPath, func(p string, info os.FileInfo, err error) error {
				if err != nil {
					return nil
				}
				if !info.IsDir() && strings.HasPrefix(info.Name(), "part.") {
					hasParts = true
				}
				return nil
			})

			if _, err := os.Stat(metaPath); os.IsNotExist(err) && hasParts {
				_ = os.RemoveAll(objectPath)
				// fmt.Println("Deleted orphan object folder:", objectPath)
			}
		}
	}
}

func StartOrphanCleanup() {
	userTickers := make(map[string]*time.Ticker)

	go func() {
		for {
			//log.Printf("[%s] ===== Orphan Cleanup: Checking users =====", time.Now().Format("15:04:05"))

			users, err := auth.LoadAllUsers()
			if err != nil {
				//log.Printf("[%s] ❌ Failed to load users: %v", time.Now().Format("15:04:05"), err)
				time.Sleep(5 * time.Second)
				continue
			}

			for _, user := range users {
				u := user // capture loop variable

				if u.OrphanInterval <= 0 {
					if t, ok := userTickers[u.Username]; ok {
						t.Stop()
						delete(userTickers, u.Username)
						//log.Printf("[%s] 🛑 Orphan cleanup disabled for user %s", time.Now().Format("15:04:05"), u.Username)
					}
					continue
				}

				// Skip if ticker already exists
				if _, ok := userTickers[u.Username]; ok {
					//log.Printf("[%s] ⏱️ Ticker already running for user %s", time.Now().Format("15:04:05"), u.Username)
					continue
				}

				interval := time.Duration(u.OrphanInterval) * time.Second
				ticker := time.NewTicker(interval)
				userTickers[u.Username] = ticker

				// Run cleanup immediately once when ticker starts
				go func(u auth.Identity, t *time.Ticker) {
					//log.Printf("[%s] 🚀 Starting orphan cleanup ticker for user %s (every %d seconds)",
					// time.Now().Format("15:04:05"), u.Username, u.OrphanInterval)
					cleanupOrphans() // first run immediately

					for range t.C {
						latestUser, err := auth.LoadUser(u.Username)
						if err != nil || latestUser.OrphanInterval <= 0 {
							t.Stop()
							delete(userTickers, u.Username)
							//log.Printf("[%s] 🛑 Stopping orphan cleanup for user %s", time.Now().Format("15:04:05"), u.Username)
							return
						}

						//log.Printf("[%s] ⏳ Running scheduled orphan cleanup for user %s", time.Now().Format("15:04:05"), u.Username)
						cleanupOrphans()
					}
				}(u, ticker)
			}

			//log.Printf("[%s] ⏱️ Sleeping before checking users again...", time.Now().Format("15:04:05"))
			time.Sleep(5 * time.Second) // just for managing tickers, not running cleanup
		}
	}()
}

func DeleteObjectHandler(w http.ResponseWriter, r *http.Request) {
	bucket := mux.Vars(r)["bucket"]
	object := mux.Vars(r)["object"]

	if bucket == "" || object == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"message": "bucket and object are required",
		})
		return
	}

	objectDir := filepath.Join(StoragePath, bucket, object)

	if _, err := os.Stat(objectDir); os.IsNotExist(err) {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"message": "object not found",
		})
		return
	}

	// 🧠 Try deleting with retries to handle file locks
	const maxRetries = 3
	for i := 0; i < maxRetries; i++ {
		err := os.RemoveAll(objectDir)
		if err == nil {
			// ✅ Successfully deleted
			auth.SaveLog(auth.LogEvent{
				Time:    time.Now(),
				Action:  "delete",
				Bucket:  bucket,
				Object:  object,
				Status:  "success",
				Message: "Object deleted successfully",
			})

			json.NewEncoder(w).Encode(map[string]interface{}{
				"success": true,
				"message": "object deleted successfully",
				"bucket":  bucket,
				"object":  object,
			})
			return
		}

		// 🧩 Detect if file is locked (Windows error)
		if strings.Contains(err.Error(), "being used by another process") {
			// 🚫 Don’t delete anything — just respond
			auth.SaveLog(auth.LogEvent{
				Time:    time.Now(),
				Action:  "delete",
				Bucket:  bucket,
				Object:  object,
				Status:  "failed",
				Message: "File is currently in use by another process",
			})

			w.WriteHeader(http.StatusConflict)
			json.NewEncoder(w).Encode(map[string]interface{}{
				"success": false,
				"message": "file is currently in use by another process, please try again later",
				"bucket":  bucket,
				"object":  object,
			})
			return
		}

		// Retry delay
		time.Sleep(500 * time.Millisecond)
	}

	// ❌ If all retries fail due to unknown reason
	w.WriteHeader(http.StatusInternalServerError)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": false,
		"message": "failed to delete object after multiple attempts",
	})
}
