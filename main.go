// // //  .\main.exe server C:\testS3 --console-address :9003

// // //  go run main.go server D:\itechz\code\S3_SERVER --console-address :9003

// // // go run main.go server D:\itechz\code\S3_SERVER\01-SERVER --console-address :9003

// // // go build -o main.exe main.go

// // /////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

// package main

// import (
// 	"embed"
// 	"flag"
// 	"fmt"
// 	"io/fs"
// 	"net"
// 	"net/http"
// 	"os"
// 	"strings"
// 	"time"

// 	"S3_SERVER/api/analytics"
// 	"S3_SERVER/api/auth"
// 	"S3_SERVER/api/bucket"
// 	"S3_SERVER/api/file"

// 	"log"

// 	"github.com/gorilla/mux"
// 	"github.com/joho/godotenv"
// )

// // Embed the entire UI folder
// //
// //go:embed ui/dist/*
// var embeddedUI embed.FS

// func CORSMiddleware(next http.Handler) http.Handler {
// 	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
// 		w.Header().Set("Access-Control-Allow-Origin", "*") // allow all origins
// 		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
// 		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, AccessKey, SecretKey, Authorization") // add Authorization
// 		w.Header().Set("Access-Control-Allow-Credentials", "true")                                          // optional, for cookies

// 		if r.Method == http.MethodOptions {
// 			w.WriteHeader(http.StatusOK)
// 			return
// 		}

// 		next.ServeHTTP(w, r)
// 	})
// }

// // ensureStorageDir ensures that the storage directory exists.
// // It automatically creates the folder (and optional subfolders) if missing.
// func ensureStorageDir(basePath string) string {
// 	// Convert to absolute path for clarity
// 	absPath, err := os.Getwd()
// 	if err != nil {
// 		log.Fatalf("❌ Failed to get current directory: %v", err)
// 	}

// 	// If relative, make it absolute
// 	if !strings.HasPrefix(basePath, "/") && !strings.Contains(basePath, ":\\") {
// 		basePath = fmt.Sprintf("%s/%s", absPath, basePath)
// 	}

// 	// Create main storage folder
// 	if err := os.MkdirAll(basePath, 0755); err != nil {
// 		log.Fatalf("❌ Failed to create storage directory %s: %v", basePath, err)
// 	}

// 	// Optional subfolders (customize as needed)
// 	// subDirs := []string{"temp"}
// 	// for _, d := range subDirs {
// 	// 	dirPath := fmt.Sprintf("%s/%s", basePath, d)
// 	// 	if err := os.MkdirAll(dirPath, 0755); err != nil {
// 	// 		log.Fatalf("❌ Failed to create subdirectory %s: %v", dirPath, err)
// 	// 	}
// 	// }

// 	log.Printf("✅ Storage directory ready at: %s", basePath)
// 	return basePath
// }
// func main() {
// 	// Default values
// 	storagePath := "./storage"
// 	consoleAddr := ":9001"
// 	err := godotenv.Load("D:/itechz/code/S3_SERVER/01-server/.env")

// 	if err != nil {
// 		log.Println("Warning: .env file not found, using default values")
// 	}

// // ================================
// // 📜 Load and display recent logs
// // ================================
// logs, err := auth.ListLogsInReverse()
// if err != nil {
// 	fmt.Println("Error loading logs:", err)
// } else if len(logs) == 0 {
// 	fmt.Println("🆕 First-time startup detected — creating initial log entry...")
// 	startupLog := auth.LogEvent{
// 		Time:    time.Now(),
// 		Action:  "server-start",
// 		Bucket:  "-",
// 		Object:  "-",
// 		Status:  "success",
// 		Message: "Mini-Minio server initialized for the first time",
// 	}
// 	if err := auth.SaveLog(startupLog); err != nil {
// 		fmt.Println("❌ Failed to create startup log:", err)
// 	} else {
// 		fmt.Println("✅ Startup log created successfully")
// 	}
// } else {
// 	fmt.Println("🗂️ Recent Logs:")
// 	for _, logEntry := range logs {
// 		fmt.Printf("- %s | %s | %s\n", logEntry.Time.Format("2006-01-02 15:04:05"), logEntry.Action, logEntry.Status)
// 	}
// }

// 	auth.LoadConfig() // <- THIS MUST BE CALLED FIRST

// 	if err := auth.EnsureIAMDirs(); err != nil {
// 		panic(err)
// 	}

// 	if err := auth.InitializeDefaultAdmin(); err != nil {
// 		panic(err)
// 	}
// 	if err := auth.InitializeDefaultStorageLimit(); err != nil {
// 		panic(err)
// 	}
// 	storagePath = ensureStorageDir(storagePath)
// 	args := os.Args[1:]
// 	if len(args) >= 2 && args[0] == "server" {
// 		storagePath = args[1]
// 		os.Args = append([]string{os.Args[0]}, args[2:]...)
// 	}

// 	flag.StringVar(&storagePath, "storage", storagePath, "Path to storage directory")
// 	flag.StringVar(&consoleAddr, "console-address", consoleAddr, "Console listen address")
// 	flag.Parse()

// 	// Ensure storage path exists
// 	_ = os.MkdirAll(storagePath, 0755)

// 	r := mux.NewRouter()
// 	// API routes
// 	api := r.PathPrefix("/api").Subrouter()

// 	protected := r.PathPrefix("/api").Subrouter()
// 	protected.Use(auth.AuthMiddleware)

// 	protected.HandleFunc("/auth/users/me", auth.GetAllUsersHandler).Methods("GET")

// 	api.Handle("/bucket", (http.HandlerFunc(bucket.CreateBucketHandler))).Methods("POST")
// 	api.Handle("/bucket/delete", (http.HandlerFunc(bucket.DeleteBucketHandler))).Methods("POST")
// 	protected.Handle("/upload", (http.HandlerFunc(file.UploadHandler))).Methods("POST")
// 	protected.Handle("/uploadmultiple", (http.HandlerFunc(file.UploadMultipleHandler))).Methods("POST")
// 	api.Handle("/backupbucket", (http.HandlerFunc(file.BackupHandler))).Methods("GET")
// 	api.Handle("/restorebucket", (http.HandlerFunc(file.RestoreHandler))).Methods("POST")

// 	api.Handle("/listObjectHandler", (http.HandlerFunc(file.ListDocumentsHandler))).Methods("GET")
// 	api.Handle("/DeleteObjectHandler", (http.HandlerFunc(file.DeleteObjectHandler))).Methods("DELETE")
// 	api.HandleFunc("/persview/{bucket}/{object}", file.ApiDownloadHandler).Methods("GET")
// 	api.HandleFunc("/view/{bucket}/{object}", file.ViewHandler).Methods("GET")

// 	api.HandleFunc("/user/create", auth.CreateUserHandler).Methods("POST")
// 	protected.HandleFunc("/auth/request-update", auth.RequestUserUpdateHandler).Methods("POST")
// 	protected.HandleFunc("/auth/verify-update", auth.VerifyUserUpdateHandler).Methods("POST")
// 	protected.HandleFunc("/auth/delect-user", auth.DeleteUserHandler).Methods("DELETE")

// 	api.HandleFunc("/log", auth.HandleListLogs).Methods("GET")
// 	api.HandleFunc("/log/download-stats", auth.HandleDownloadStats).Methods("GET")
// 	api.HandleFunc("/log/last-two", auth.HandleLastTwoEventLogs).Methods("GET")
// 	api.HandleFunc("/policy/create", auth.CreatePolicyHandler).Methods("POST")
// 	api.HandleFunc("/policy/list", auth.ListPoliciesHandler).Methods("GET")
// 	api.HandleFunc("/login", auth.LoginHandler).Methods("POST")
// 	api.HandleFunc("/auth/verify-password", auth.VerifyPasswordHandler).Methods("POST")

// 	// Bucket routes (protected)
// 	api.HandleFunc("/auth/forgot-password", auth.ForgotPasswordHandler).Methods("POST")
// 	api.HandleFunc("/auth/reset-password", auth.ResetPasswordHandler).Methods("POST")
// 	protected.HandleFunc("/bucket/create", bucket.CreateBucketHandler).Methods("POST")
// 	api.HandleFunc("/bucket/list", bucket.ListBucketsHandler).Methods("GET")

// 	api.HandleFunc("/auth/add-key", auth.AddAccessKeyHandler).Methods("POST")
// 	protected.HandleFunc("/auth/list-keys", auth.ListKeysHandler).Methods("GET")
// 	protected.HandleFunc("/auth/delete-key", auth.DeleteKeyHandler).Methods("DELETE")

// 	// =======================
// 	// Analytics API
// 	// =======================
// 	api.HandleFunc("/analytics/bucket", analytics.BucketAnalyticsHandler).Methods("GET")
// 	api.HandleFunc("/analytics/server", analytics.ServerAnalyticsHandler).Methods("GET")

// 	api.HandleFunc("/generate-license", auth.GenerateStorageLicense).Methods("GET")
// 	api.HandleFunc("/activate-license", auth.ActivateStorageLicense).Methods("POST")
// 	api.HandleFunc("/list-license", auth.ListLicensesHandler).Methods("GET")

// 	// Serve embedded UI with SPA fallback
// 	uiFS, _ := fs.Sub(embeddedUI, "ui/dist")
// 	fileServer := http.FileServer(http.FS(uiFS))

// 	r.PathPrefix("/").HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
// 		path := strings.TrimPrefix(r.URL.Path, "/")

// 		// Check if the requested file exists
// 		if _, err := fs.Stat(uiFS, path); err == nil {
// 			fileServer.ServeHTTP(w, r)
// 			return
// 		}

// 		// Fallback to index.html for React routes
// 		indexFile, err := uiFS.Open("index.html")
// 		if err != nil {
// 			http.Error(w, "index.html not found", http.StatusInternalServerError)
// 			return
// 		}
// 		defer indexFile.Close()

// 		stat, _ := indexFile.Stat()
// 		content, _ := fs.ReadFile(uiFS, "index.html")

// 		w.Header().Set("Content-Type", "text/html; charset=utf-8")
// 		http.ServeContent(w, r, "index.html", stat.ModTime(), strings.NewReader(string(content)))
// 	})

// 	// Detect LAN IP
// 	ip := getLocalIP()

// 	// Apply CORS globally
// 	r.Use(CORSMiddleware)
// 	// Server info
// 	fmt.Println("====================================================")
// 	fmt.Printf("🚀 Mini-Minio running on %s\n", consoleAddr)
// 	fmt.Println()
// 	fmt.Println("  API Endpoints:")
// 	fmt.Printf("    POST   http://%s%s/api/auth\n", ip, consoleAddr)
// 	fmt.Printf("    POST   http://%s%s/api/bucket\n", ip, consoleAddr)
// 	fmt.Printf("    POST   http://%s%s/api/upload\n", ip, consoleAddr)
// 	fmt.Printf("    GET    http://%s%s/api/preview/{bucket}/{object}\n", ip, consoleAddr)
// 	fmt.Println()
// 	fmt.Println("  UI (React App):")
// 	fmt.Printf("    http://%s%s/\n", ip, consoleAddr)
// 	fmt.Println("====================================================")

// 	if err := http.ListenAndServe(consoleAddr, r); err != nil {
// 		fmt.Println("Server error:", err)
// 	}
// }

// 	func getLocalIP() string {
// 		addrs, err := net.InterfaceAddrs()
// 		if err != nil {
// 			return "localhost"
// 		}
// 		for _, addr := range addrs {
// 			if ipnet, ok := addr.(*net.IPNet); ok && !ipnet.IP.IsLoopback() {
// 				if ipnet.IP.To4() != nil && !strings.HasPrefix(ipnet.IP.String(), "169.") {
// 					return ipnet.IP.String()
// 				}
// 			}
// 		}
// 		return "localhost"
// 	}

// package main

// import (
// 	"embed"
// 	"flag"
// 	"fmt"
// 	"io/fs"
// 	"log"
// 	"net"
// 	"net/http"
// 	"os"
// 	"strings"

// 	"S3_SERVER/api/analytics"
// 	"S3_SERVER/api/auth"
// 	"S3_SERVER/api/bucket"
// 	"S3_SERVER/api/file"

// 	"github.com/gorilla/mux"
// 	"github.com/joho/godotenv"
// )

// // ==============================
// // 🔹 Embed Frontend Build Files
// // ==============================
// //
// //go:embed ui/dist/*
// var embeddedUI embed.FS

// // -------------------------------
// // 🧩 CORS Middleware
// // -------------------------------
// func CORSMiddleware(next http.Handler) http.Handler {
// 	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
// 		origin := r.Header.Get("Origin")
// 		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
// 		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, AccessKey, SecretKey")
// 		w.Header().Set("Access-Control-Allow-Credentials", "true")
// 		w.Header().Set("Access-Control-Allow-Origin", origin)
// 		w.Header().Set("Vary", "Origin")

// 		if r.Method == http.MethodOptions {
// 			w.WriteHeader(http.StatusOK)
// 			return
// 		}
// 		next.ServeHTTP(w, r)
// 	})
// }

// // -------------------------------
// // 📁 Ensure Storage Directory
// // -------------------------------
// func ensureStorageDir(basePath string) string {
// 	if err := os.MkdirAll(basePath, 0755); err != nil {
// 		log.Fatalf("❌ Failed to create storage directory %s: %v", basePath, err)
// 	}
// 	log.Printf("✅ Storage directory ready at: %s", basePath)
// 	return basePath
// }

// // -------------------------------
// // 🌐 Get Local LAN IP
// // -------------------------------
// func getLocalIP() string {
// 	addrs, err := net.InterfaceAddrs()
// 	if err != nil {
// 		return "127.0.0.1"
// 	}
// 	for _, addr := range addrs {
// 		if ipnet, ok := addr.(*net.IPNet); ok && !ipnet.IP.IsLoopback() {
// 			if ipnet.IP.To4() != nil && !strings.HasPrefix(ipnet.IP.String(), "169.") {
// 				return ipnet.IP.String()
// 			}
// 		}
// 	}
// 	return "127.0.0.1"
// }

// // -------------------------------
// // 🚀 MAIN ENTRY
// // -------------------------------
// func main() {
// 	_ = godotenv.Load(".env")

// 	// Default values
// 	storagePath := "./storage"
// 	apiAddr := ":9000"
// 	consoleAddr := ":9001"

// 	// Handle MinIO-like CLI args
// 	args := os.Args[1:]
// 	if len(args) >= 2 && args[0] == "server" {
// 		storagePath = args[1]
// 		os.Args = append([]string{os.Args[0]}, args[2:]...)
// 	}

// 	// Parse flags (to allow override)
// 	flag.StringVar(&storagePath, "storage", storagePath, "Path to storage directory")
// 	flag.StringVar(&apiAddr, "api-address", apiAddr, "API listen address")
// 	flag.StringVar(&consoleAddr, "console-address", consoleAddr, "Console listen address")
// 	flag.Parse()

// 	storagePath = ensureStorageDir(storagePath)

// 	// IAM + Config
// 	auth.LoadConfig()
// 	_ = auth.EnsureIAMDirs()
// 	_ = auth.InitializeDefaultAdmin()
// 	_ = auth.InitializeDefaultStorageLimit()

// 	// -----------------------
// 	// 🔹 Router Setup
// 	// -----------------------
// 	r := mux.NewRouter()
// 	r.Use(CORSMiddleware)

// 	// API Routes
// 	api := r.PathPrefix("/api").Subrouter()
// 	protected := r.PathPrefix("/api").Subrouter()
// 	protected.Use(auth.AuthMiddleware)

// 	protected.HandleFunc("/auth/users/me", auth.GetAllUsersHandler).Methods("GET")
// 	api.HandleFunc("/bucket", bucket.CreateBucketHandler).Methods("POST")
// 	api.HandleFunc("/bucket/delete", bucket.DeleteBucketHandler).Methods("POST")
// 	protected.HandleFunc("/upload", file.UploadHandler).Methods("POST")
// 	protected.HandleFunc("/uploadmultiple", file.UploadMultipleHandler).Methods("POST")
// 	api.HandleFunc("/backupbucket", file.BackupHandler).Methods("GET")
// 	api.HandleFunc("/restorebucket", file.RestoreHandler).Methods("POST")
// 	api.HandleFunc("/listObjectHandler", file.ListDocumentsHandler).Methods("GET")
// 	api.HandleFunc("/DeleteObjectHandler", file.DeleteObjectHandler).Methods("DELETE")
// 	api.HandleFunc("/persview/{bucket}/{object}", file.ApiDownloadHandler).Methods("GET")
// 	api.HandleFunc("/view/{bucket}/{object}", file.ViewHandler).Methods("GET")
// 	api.HandleFunc("/user/create", auth.CreateUserHandler).Methods("POST")
// 	protected.HandleFunc("/auth/request-update", auth.RequestUserUpdateHandler).Methods("POST")
// 	protected.HandleFunc("/auth/verify-update", auth.VerifyUserUpdateHandler).Methods("POST")
// 	protected.HandleFunc("/auth/delect-user", auth.DeleteUserHandler).Methods("DELETE")
// 	api.HandleFunc("/log", auth.HandleListLogs).Methods("GET")
// 	api.HandleFunc("/log/download-stats", auth.HandleDownloadStats).Methods("GET")
// 	api.HandleFunc("/log/last-two", auth.HandleLastTwoEventLogs).Methods("GET")
// 	api.HandleFunc("/policy/create", auth.CreatePolicyHandler).Methods("POST")
// 	api.HandleFunc("/policy/list", auth.ListPoliciesHandler).Methods("GET")
// 	api.HandleFunc("/login", auth.LoginHandler).Methods("POST")
// 	api.HandleFunc("/auth/verify-password", auth.VerifyPasswordHandler).Methods("POST")
// 	api.HandleFunc("/auth/forgot-password", auth.ForgotPasswordHandler).Methods("POST")
// 	api.HandleFunc("/auth/reset-password", auth.ResetPasswordHandler).Methods("POST")
// 	protected.HandleFunc("/bucket/create", bucket.CreateBucketHandler).Methods("POST")
// 	api.HandleFunc("/bucket/list", bucket.ListBucketsHandler).Methods("GET")
// 	api.HandleFunc("/auth/add-key", auth.AddAccessKeyHandler).Methods("POST")
// 	protected.HandleFunc("/auth/list-keys", auth.ListKeysHandler).Methods("GET")
// 	protected.HandleFunc("/auth/delete-key", auth.DeleteKeyHandler).Methods("DELETE")
// 	api.HandleFunc("/analytics/bucket", analytics.BucketAnalyticsHandler).Methods("GET")
// 	api.HandleFunc("/analytics/server", analytics.ServerAnalyticsHandler).Methods("GET")
// 	api.HandleFunc("/generate-license", auth.GenerateStorageLicense).Methods("GET")
// 	api.HandleFunc("/activate-license", auth.ActivateStorageLicense).Methods("POST")
// 	api.HandleFunc("/list-license", auth.ListLicensesHandler).Methods("GET")

// 	// -----------------------
// 	// 🔹 Web UI
// 	// -----------------------
// 	uiFS, _ := fs.Sub(embeddedUI, "ui/dist")
// 	fileServer := http.FileServer(http.FS(uiFS))

// 	r.PathPrefix("/").Handler(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
// 		path := strings.TrimPrefix(req.URL.Path, "/")
// 		if _, err := fs.Stat(uiFS, path); err == nil {
// 			fileServer.ServeHTTP(w, req)
// 			return
// 		}
// 		content, _ := fs.ReadFile(uiFS, "index.html")
// 		w.Header().Set("Content-Type", "text/html; charset=utf-8")
// 		w.Write(content)
// 	}))

// 	// -----------------------
// 	// 🔹 Display Info
// 	// -----------------------
// 	lanIP := getLocalIP()
// 	rootUser := os.Getenv("ROOT_USER")
// 	if rootUser == "" {
// 		rootUser = "minioadmin"
// 	}
// 	rootPass := os.Getenv("ROOT_PASS")
// 	if rootPass == "" {
// 		rootPass = "minioadmin"
// 	}

// 	fmt.Println()
// 	fmt.Println("Mini-Minio Object Storage Server")
// 	fmt.Println("License: AGPLv3")
// 	fmt.Println("Version: RELEASE.2025-09-07T16-13-09Z (go1.24.6 windows/amd64)")
// 	fmt.Println()
// 	fmt.Printf("API:     http://%s%s\n", lanIP, apiAddr)
// 	fmt.Printf("WebUI:   http://%s%s\n", lanIP, consoleAddr)
// 	fmt.Printf("RootUser: %s\n", rootUser)
// 	fmt.Printf("RootPass: %s\n", rootPass)
// 	fmt.Println("====================================================")

// 	// -----------------------
// 	// 🔹 Start Servers
// 	// -----------------------
// 	go func() {
// 		fmt.Printf("INFO: API + WebUI listening on %s\n", apiAddr)
// 		if err := http.ListenAndServe(apiAddr, r); err != nil {
// 			fmt.Println("❌ Error on API port:", err)
// 		}
// 	}()

// 	fmt.Printf("INFO: Console + WebUI listening on %s\n", consoleAddr)
// 	if err := http.ListenAndServe(consoleAddr, r); err != nil {
// 		fmt.Println("❌ Error on Console port:", err)
// 	}
// }

package main

import (
	"embed"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"strings"

	"S3_SERVER/api/analytics"
	"S3_SERVER/api/auth"
	"S3_SERVER/api/bucket"
	"S3_SERVER/api/file"

	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
)

// =============================================
// 🔹 Embed Frontend Build Files
// =============================================
//
//go:embed ui/dist/*
var embeddedUI embed.FS

// =============================================
// 🔹 CORS Middleware
// =============================================
func CORSMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" {
			w.Header().Set("Access-Control-Allow-Origin", origin)
		} else {
			w.Header().Set("Access-Control-Allow-Origin", "*")
		}
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, AccessKey, SecretKey")
		w.Header().Set("Access-Control-Allow-Credentials", "true")
		w.Header().Set("Vary", "Origin")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// =============================================
// 📁 Ensure Storage Directory
// =============================================
func ensureStorageDir(basePath string) string {
	if err := os.MkdirAll(basePath, 0755); err != nil {
		log.Fatalf("❌ Failed to create storage directory %s: %v", basePath, err)
	}
	log.Printf("✅ Storage directory ready at: %s", basePath)
	return basePath
}

// =============================================
// 🌐 Get Local LAN IP
// =============================================
func getLocalIP() string {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return "127.0.0.1"
	}
	for _, addr := range addrs {
		if ipnet, ok := addr.(*net.IPNet); ok && !ipnet.IP.IsLoopback() {
			if ipnet.IP.To4() != nil && !strings.HasPrefix(ipnet.IP.String(), "169.") {
				return ipnet.IP.String()
			}
		}
	}
	return "127.0.0.1"
}

// =============================================
// 🚀 MAIN ENTRY
// =============================================
func main() {
	_ = godotenv.Load(".env")

	// Default values
	storagePath := "./storage"
	apiAddr := ":9000"
	consoleAddr := ":9001"

	// Handle CLI args
	args := os.Args[1:]
	if len(args) >= 2 && args[0] == "server" {
		storagePath = args[1]
		os.Args = append([]string{os.Args[0]}, args[2:]...)
	}

	flag.StringVar(&storagePath, "storage", storagePath, "Path to storage directory")
	flag.StringVar(&apiAddr, "api-address", apiAddr, "API listen address")
	flag.StringVar(&consoleAddr, "console-address", consoleAddr, "Console listen address")
	flag.Parse()

	storagePath = ensureStorageDir(storagePath)
	users, err := auth.LoadAllUsers()
	if err != nil {
		log.Println("Failed to load users:", err)
	} else {
		for _, user := range users {
			log.Printf("Orphan cleanup interval for user %s is %d seconds", user.Username, user.OrphanInterval)
		}
	}

	// ✅ Start the orphan cleanup goroutine here!
	file.StartOrphanCleanup()

	// Load configs and IAM initialization
	auth.LoadConfig()
	_ = auth.EnsureIAMDirs()
	_ = auth.InitializeDefaultAdmin()
	_ = auth.InitializeDefaultStorageLimit()
	// =============================================
	// 🔹 Router Setup
	// =============================================
	r := mux.NewRouter()
	r.Use(CORSMiddleware)

	api := r.PathPrefix("/api").Subrouter()
	protected := r.PathPrefix("/api").Subrouter()
	protected.Use(auth.AuthMiddleware)

	// ----------------- AUTH ROUTES -----------------
	api.HandleFunc("/login", auth.LoginHandler).Methods("POST")
	api.HandleFunc("/auth/verify-password", auth.VerifyPasswordHandler).Methods("POST")
	api.HandleFunc("/auth/forgot-password", auth.ForgotPasswordHandler).Methods("POST")
	api.HandleFunc("/auth/reset-password", auth.ResetPasswordHandler).Methods("POST")
	api.HandleFunc("/auth/add-key", auth.AddAccessKeyHandler).Methods("POST")

	protected.HandleFunc("/auth/users/me", auth.GetAllUsersHandler).Methods("GET")
	protected.HandleFunc("/auth/request-update", auth.RequestUserUpdateHandler).Methods("POST")
	protected.HandleFunc("/auth/verify-update", auth.VerifyUserUpdateHandler).Methods("POST")
	protected.HandleFunc("/auth/delete-user", auth.DeleteUserHandler).Methods("DELETE")
	protected.HandleFunc("/auth/list-keys", auth.ListKeysHandler).Methods("GET")
	protected.HandleFunc("/auth/delete-key", auth.DeleteKeyHandler).Methods("DELETE")

	// ----------------- BUCKET ROUTES -----------------
	api.HandleFunc("/bucket/list", bucket.ListBucketsHandler).Methods("GET")
	api.HandleFunc("/bucket/delete", bucket.DeleteBucketHandler).Methods("POST")
	protected.HandleFunc("/bucket/create", bucket.CreateBucketHandler).Methods("POST")
	api.HandleFunc("/create-subfolder/{bucket}/{folderPath:.*}", bucket.CreateSubFolderHandler).Methods("POST")

	// ----------------- FILE ROUTES -----------------
	api.HandleFunc("/update-orphan-interval", auth.UpdateOrphanIntervalHandler).Methods("POST")
	api.HandleFunc("/upload/{bucket}/{object:.*}", file.UploadHandlerBin).Methods("PUT", "POST")
	protected.HandleFunc("/uploadmultiple", file.UploadMultipleHandler).Methods("POST")
	api.HandleFunc("/listObjectHandler", file.ListFilesHandlers).Methods("GET")
	api.HandleFunc("/delete/{bucket}/{object:.*}", file.DeleteObjectHandler).Methods("DELETE")

	api.HandleFunc("/view/{bucket}/{object:.*}", file.ApiDownloadHandler).Methods("GET")
	api.HandleFunc("/persview/{bucket}/{object:.*}", file.ViewHandler).Methods("GET")
	api.HandleFunc("/backupbucket", file.BackupHandler).Methods("GET")
	api.HandleFunc("/restorebucket", file.RestoreHandler).Methods("POST")

	// ----------------- ANALYTICS ROUTES -----------------
	api.HandleFunc("/analytics/bucket", analytics.BucketAnalyticsHandler).Methods("GET")
	api.HandleFunc("/analytics/bucket/{bucket}/{folderPath:.*}", analytics.BucketAnalyticspathHandler).Methods("GET")
	api.HandleFunc("/analytics/Summary/{bucket}", analytics.BucketSummaryAnalyticsHandler).Methods("GET")
	api.HandleFunc("/analytics/server", analytics.ServerAnalyticsHandler).Methods("GET")

	// ----------------- LICENSE ROUTES -----------------
	api.HandleFunc("/generate-license", auth.GenerateStorageLicense).Methods("GET")
	api.HandleFunc("/activate-license", auth.ActivateStorageLicense).Methods("POST")
	api.HandleFunc("/list-license", auth.ListLicensesHandler).Methods("GET")

	// ----------------- LOG ROUTES -----------------
	api.HandleFunc("/log", auth.HandleListLogs).Methods("GET")
	api.HandleFunc("/log/download-stats", auth.HandleDownloadStats).Methods("GET")
	api.HandleFunc("/log/last-two", auth.HandleLastTwoEventLogs).Methods("GET")

	// =============================================
	// 🌐 Web UI Setup (React Frontend)
	// =============================================
	uiFS, _ := fs.Sub(embeddedUI, "ui/dist")
	fileServer := http.FileServer(http.FS(uiFS))

	// Serve frontend for all non-/api paths
	r.PathPrefix("/").Handler(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		// If the requested file exists, serve it
		path := strings.TrimPrefix(req.URL.Path, "/")
		if _, err := fs.Stat(uiFS, path); err == nil {
			fileServer.ServeHTTP(w, req)
			return
		}

		// Otherwise, fallback to index.html for React Router
		content, err := fs.ReadFile(uiFS, "index.html")
		if err != nil {
			http.Error(w, "index.html not found", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		w.Write(content)
	}))

	// =============================================
	// 🖥️ Display Server Info
	// =============================================
	lanIP := getLocalIP()
	rootUser := os.Getenv("ROOT_USER")
	if rootUser == "" {
		rootUser = "minioadmin"
	}
	rootPass := os.Getenv("ROOT_PASS")
	if rootPass == "" {
		rootPass = "minioadmin"
	}

	fmt.Println()
	fmt.Println("============================================")
	fmt.Println("🧊 Mini-MinIO Object Storage Server")
	fmt.Println("License: AGPLv3")
	fmt.Println("Version: RELEASE.2025-09-07T16-13-09Z (go1.24.6 windows/amd64)")
	fmt.Println("--------------------------------------------")
	fmt.Printf("📦 API:     http://%s%s\n", lanIP, apiAddr)
	fmt.Printf("🖥️  WebUI:   http://%s%s\n", lanIP, consoleAddr)
	fmt.Printf("👤 RootUser: %s\n", rootUser)
	fmt.Printf("🔑 RootPass: %s\n", rootPass)
	fmt.Println("============================================")

	// =============================================
	// 🚀 Start Servers
	// =============================================
	go func() {
		fmt.Printf("INFO: API listening on %s\n", apiAddr)
		if err := http.ListenAndServe(apiAddr, r); err != nil {
			fmt.Println("❌ Error on API port:", err)
		}
	}()

	fmt.Printf("INFO: Console + WebUI listening on %s\n", consoleAddr)
	if err := http.ListenAndServe(consoleAddr, r); err != nil {
		fmt.Println("❌ Error on Console port:", err)
	}
}
