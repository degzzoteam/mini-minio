package file

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
)

func RestoreCompany(backupFile, password, bucketName string) error {
	// Open the backup file
	file, err := os.Open(backupFile)
	if err != nil {
		return err
	}
	defer file.Close()

	// Read first line for password
	var firstLine []byte
	buf := make([]byte, 1)
	for {
		_, err := file.Read(buf)
		if err != nil {
			return fmt.Errorf("invalid backup format")
		}
		if buf[0] == '\n' {
			break
		}
		firstLine = append(firstLine, buf[0])
	}

	storedPassword := string(firstLine)
	if storedPassword != password {
		return fmt.Errorf("invalid password")
	}

	// Read rest of the backup
	data, _ := io.ReadAll(file)
	sections := splitBackupData(string(data))

	// Create the bucket folder if not exists
	bucketPath := filepath.Join(StoragePath, bucketName)
	os.MkdirAll(bucketPath, 0755)

	// Restore files inside the bucket folder
	for path, content := range sections {
		fullPath := filepath.Join(bucketPath, path) // put inside bucket folder
		os.MkdirAll(filepath.Dir(fullPath), 0755)
		os.WriteFile(fullPath, []byte(content), 0644)
	}

	return nil
}

func BackupCompanyStream(companyName, password string, w io.Writer) error {
	src := filepath.Join(StoragePath, companyName)
	if _, err := os.Stat(src); os.IsNotExist(err) {
		return fmt.Errorf("company folder not found")
	}

	// Write password as first line
	if password != "" {
		w.Write([]byte(password + "\n"))
	} else {
		w.Write([]byte("\n"))
	}

	// Walk through the company folder
	return filepath.Walk(src, func(path string, info os.FileInfo, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}

		if info.IsDir() {
			return nil
		}

		relPath, _ := filepath.Rel(src, path)
		w.Write([]byte(relPath + "\n")) // store file path

		srcFile, err := os.Open(path)
		if err != nil {
			return err
		}
		defer srcFile.Close()

		data, _ := io.ReadAll(srcFile)
		w.Write(data)
		w.Write([]byte("\n---END---\n")) // separator
		return nil
	})
}

func BackupHandler(w http.ResponseWriter, r *http.Request) {
	company := r.URL.Query().Get("company")
	password := r.URL.Query().Get("password")
	if company == "" {
		JsonResponse(w, JsonDataResponse{Success: false, Message: "Company required"}, http.StatusBadRequest)
		return
	}

	// Set the headers so the browser will download the file
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s.mineminio\"", company))
	w.Header().Set("Content-Type", "application/octet-stream")

	// Directly stream backup to client
	if err := BackupCompanyStream(company, password, w); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}
func RestoreCompanyStream(r io.Reader, password, bucketName string) error {
	// Read the first line for the password
	var firstLine []byte
	buf := make([]byte, 1)
	for {
		_, err := r.Read(buf)
		if err != nil {
			return fmt.Errorf("invalid backup format")
		}
		if buf[0] == '\n' {
			break
		}
		firstLine = append(firstLine, buf[0])
	}

	storedPassword := string(firstLine)
	if storedPassword != password {
		return fmt.Errorf("invalid password")
	}

	// Read the rest of the backup
	data, _ := io.ReadAll(r)
	sections := splitBackupData(string(data))

	// Create the bucket folder if not exists
	bucketPath := filepath.Join(StoragePath, bucketName)
	os.MkdirAll(bucketPath, 0755)

	// Restore files directly inside the bucket folder
	for path, content := range sections {
		fullPath := filepath.Join(bucketPath, path)
		os.MkdirAll(filepath.Dir(fullPath), 0755)
		os.WriteFile(fullPath, []byte(content), 0644)
	}

	return nil
}

// --- HTTP Handler ---
func RestoreHandler(w http.ResponseWriter, r *http.Request) {
	// Parse multipart form
	file, _, err := r.FormFile("backupFile")
	if err != nil {
		JsonResponse(w, JsonDataResponse{Success: false, Message: "Backup file required"}, http.StatusBadRequest)
		return
	}
	defer file.Close()

	password := r.FormValue("password")
	bucketName := r.FormValue("bucketname")

	// Directly restore from the uploaded file stream
	if err := RestoreCompanyStream(file, password, bucketName); err != nil {
		JsonResponse(w, JsonDataResponse{Success: false, Message: err.Error()}, http.StatusUnauthorized)
		return
	}

	JsonResponse(w, JsonDataResponse{Success: true, Message: "Restore completed"}, http.StatusOK)
}

// --- Helper: split backup data ---
func splitBackupData(data string) map[string]string {
	res := make(map[string]string)
	parts := []byte(data)
	var currentFile string
	var content []byte
	lines := bytesToLines(parts)
	for _, line := range lines {
		if line == "---END---" {
			res[currentFile] = string(content)
			currentFile = ""
			content = nil
			continue
		}
		if currentFile == "" {
			currentFile = line
		} else {
			content = append(content, []byte(line+"\n")...)
		}
	}
	return res
}

func bytesToLines(data []byte) []string {
	var lines []string
	var line []byte
	for _, b := range data {
		if b == '\n' {
			lines = append(lines, string(line))
			line = nil
		} else {
			line = append(line, b)
		}
	}
	if len(line) > 0 {
		lines = append(lines, string(line))
	}
	return lines
}
