package handlers

import (
	"net/http"

	"file-sharing-server/httpresponse"
	"file-sharing-server/models"
)

type APIError = httpresponse.APIError
type ErrorResponse = httpresponse.ErrorResponse

// UploadResponse is returned after a successful upload.
type UploadResponse struct {
	Message string       `json:"message" example:"File uploaded successfully"`
	File    *models.File `json:"file"`
}

// MetadataResponse wraps a file's metadata.
type MetadataResponse struct {
	File *models.File `json:"file"`
}

// Pagination describes the page returned by a list request.
type Pagination struct {
	Page  int64 `json:"page" example:"1"`
	Limit int64 `json:"limit" example:"50"`
	Count int   `json:"count" example:"2"`
}

// ListResponse is returned when listing files.
type ListResponse struct {
	Files      []models.File `json:"files"`
	Pagination Pagination    `json:"pagination"`
}

// UserListResponse is returned when an administrator lists users.
type UserListResponse struct {
	Users      []AuthUserResponse `json:"users"`
	Pagination Pagination         `json:"pagination"`
}

// WriteJSON writes a JSON response with the provided HTTP status.
func WriteJSON(w http.ResponseWriter, status int, data any) {
	httpresponse.WriteJSON(w, status, data)
}

// WriteError writes a standardized JSON error response.
func WriteError(
	w http.ResponseWriter,
	status int,
	code string,
	message string,
) {
	httpresponse.WriteError(w, status, code, message)
}
