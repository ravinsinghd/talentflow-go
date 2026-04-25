package handlers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"

	"github.com/google/uuid"
)

// UploadResumeHandler handles POST requests to /api/resumes/upload
func (h *Handler) UploadResumeHandler(w http.ResponseWriter, r *http.Request) {
	// Parse multipart form
	// Max upload size: 10MB
	r.ParseMultipartForm(10 << 20)

	file, handler, err := r.FormFile("resume")
	if err != nil {
		http.Error(w, "Error retrieving the file", http.StatusBadRequest)
		return
	}
	defer file.Close()

	fmt.Printf("Uploaded File: %+v\n", handler.Filename)
	fmt.Printf("File Size: %+v\n", handler.Size)
	fmt.Printf("MIME Header: %+v\n", handler.Header)

	// Create destination directory if it doesn't exist
	dstDir := os.Getenv("RESUMES_DIR")
	if dstDir == "" {
		dstDir = "resumes/pending"
	}
	if _, err := os.Stat(dstDir); os.IsNotExist(err) {
		os.MkdirAll(dstDir, os.ModePerm)
	}

	// Create destination file with UUID in name
	newFilename := fmt.Sprintf("resume_%s_%s", uuid.New().String(), handler.Filename)
	dstPath := filepath.Join(dstDir, newFilename)
	dst, err := os.Create(dstPath)
	if err != nil {
		http.Error(w, "Error creating destination file", http.StatusInternalServerError)
		return
	}
	defer dst.Close()

	// Copy the uploaded file to the destination file
	if _, err := io.Copy(dst, file); err != nil {
		http.Error(w, "Error saving the file", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	fmt.Fprintf(w, "Successfully Uploaded File\n")

	// Trigger Kestra Flow in background
	go h.triggerKestraFlow(newFilename)
}

func (h *Handler) triggerKestraFlow(fileID string) {
	kestraURL := os.Getenv("KESTRA_URL")
	namespace := os.Getenv("KESTRA_NAMESPACE")
	if kestraURL == "" || namespace == "" {
		fmt.Printf("Kestra configuration missing: URL=%s, Namespace=%s\n", kestraURL, namespace)
		return
	}

	// Kestra API endpoint for triggering execution
	url := fmt.Sprintf("%s/api/v1/executions/%s/process_resume", kestraURL, namespace)

	// Prepare multipart form data
	var b bytes.Buffer
	w := multipart.NewWriter(&b)
	fw, err := w.CreateFormField("file_id")
	if err != nil {
		fmt.Printf("Error creating form field: %v\n", err)
		return
	}
	if _, err := fw.Write([]byte(fileID)); err != nil {
		fmt.Printf("Error writing form field: %v\n", err)
		return
	}
	w.Close()

	req, err := http.NewRequest("POST", url, &b)
	if err != nil {
		fmt.Printf("Error creating Kestra request: %v\n", err)
		return
	}
	req.Header.Set("Content-Type", w.FormDataContentType())
	
	username := os.Getenv("KESTRA_USERNAME")
	password := os.Getenv("KESTRA_PASSWORD")
	if username != "" && password != "" {
		req.SetBasicAuth(username, password)
	}

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Printf("Error triggering Kestra flow: %v\n", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		fmt.Printf("Kestra returned non-OK status: %d\n", resp.StatusCode)
		// Read body for more info
		body, _ := io.ReadAll(resp.Body)
		fmt.Printf("Kestra error body: %s\n", string(body))
		return
	}

	fmt.Printf("Successfully triggered Kestra flow for file: %s\n", fileID)
}

// ProcessResumeHandler handles POST requests from Kestra to /api/resumes/process
func (h *Handler) ProcessResumeHandler(w http.ResponseWriter, r *http.Request) {
	var payload map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "Invalid payload", http.StatusBadRequest)
		return
	}

	fileID := payload["file_id"]
	fmt.Printf("Received processing request for file: %v\n", fileID)

	// TODO: Implement actual processing logic here
	// e.g., call Python backend, use LLM, etc.

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"status":  "processing_started",
		"file_id": fmt.Sprintf("%v", fileID),
	})
}
