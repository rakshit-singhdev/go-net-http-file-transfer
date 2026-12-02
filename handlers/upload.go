package handlers

import (
	"encoding/json"
	"errors"
	"file-sharing-server/middleware"
	"file-sharing-server/services"
	"fmt"
	"net/http"
	"path/filepath"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type FileHandler struct {
	fileServices  *services.FileService
	maxUploadSize int64
}

func NewFileHandler(
	fileServices *services.FileService,
	maxUploadSize int64,
) *FileHandler {
	return &FileHandler{
		fileServices:  fileServices,
		maxUploadSize: maxUploadSize,
	}
}

// Upload godoc
//
//	@Summary		Upload a file
//	@Description	Uploads a file via multipart/form-data. The file expires after the configured TTL. Limited to 10 uploads per minute per client IP.
//	@Tags			files
//	@Accept			multipart/form-data
//	@Produce		json
//	@Security		BearerAuth
//	@Param			file	formData	file	true	"File to upload"
//	@Success		201		{object}	UploadResponse
//	@Header			201		{integer}	X-RateLimit-Limit		"Maximum uploads allowed in the window"
//	@Header			201		{integer}	X-RateLimit-Remaining	"Uploads remaining in the current window"
//	@Failure		400		{object}	ErrorResponse	"Invalid client IP or multipart request"
//	@Failure		401		{object}	ErrorResponse	"Missing or invalid bearer token"
//	@Failure		413		{object}	ErrorResponse	"File too large"
//	@Failure		429		{object}	ErrorResponse	"Upload rate limit exceeded"
//	@Header			429		{integer}	X-RateLimit-Limit		"Maximum uploads allowed in the window"
//	@Header			429		{integer}	X-RateLimit-Remaining	"Uploads remaining in the current window"
//	@Header			429		{integer}	Retry-After				"Seconds until the rate limit window resets"
//	@Failure		500		{object}	ErrorResponse	"Unable to upload file"
//	@Router			/api/files [post]
func (h *FileHandler) Upload(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, h.maxUploadSize)

	ownerID, ok := r.Context().Value(
		middleware.UserIDContextKey,
	).(bson.ObjectID)

	if !ok {
		WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Unauthorized")
		return
	}

	if err := r.ParseMultipartForm(32 << 20); err != nil {
		var maxBytesErr *http.MaxBytesError

		if errors.As(err, &maxBytesErr) {
			WriteError(w, http.StatusRequestEntityTooLarge, "FILE_TOO_LARGE", "File too large")
			return
		}

		WriteError(w, http.StatusBadRequest, "INVALID_MULTIPART_REQUEST", "Invalid multipart request")
		return
	}

	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}

	file, header, err := r.FormFile("file")

	if err != nil {
		WriteError(w, http.StatusBadRequest, "FILE_REQUIRED", "File is required")
		return
	}
	defer file.Close()

	buffer := make([]byte, 512)
	n, _ := file.Read(buffer)
	contentType := http.DetectContentType(buffer[:n])

	if _, err := file.Seek(0, 0); err != nil {
		WriteError(w, http.StatusInternalServerError, "FILE_READ_FAILED", "Unable to read file")
		return
	}

	uploadedFile, err := h.fileServices.Upload(
		r.Context(),
		services.UploadInput{
			OwnerID:     ownerID,
			Name:        filepath.Base(header.Filename),
			ContentType: contentType,
			Content:     file,
		},
	)
	if err != nil {
		fmt.Println("Upload error:", err)
		WriteError(w, http.StatusInternalServerError, "FILE_UPLOAD_FAILED", "Unable to upload file")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	response := UploadResponse{
		Message: "File uploaded successfully",
		File:    uploadedFile,
	}

	if err := json.NewEncoder(w).Encode(response); err != nil {
		fmt.Println("Response encoding error:", err)
	}

}
