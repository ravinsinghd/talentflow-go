package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"github.com/google/uuid"
)

func uploadResumeHandler(w http.ResponseWriter, r *http.Request) {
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

	// Create destination directory if it doesn't exist (redundant since I ran mkdir, but good practice)
	// Get destination directory from environment variable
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
}
