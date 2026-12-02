package handlers

import (
	"errors"
	"net/http"
	"net/mail"
	"strconv"
	"strings"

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

type PaginationParams struct {
    Page  int64
    Limit int64
    Skip  int64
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

func IsValidEmail(email string) bool {
    email = strings.TrimSpace(email)

    if email == "" || len(email) > 254 {
        return false
    }

    addr, err := mail.ParseAddress(email)
    if err != nil {
        return false
    }

    return addr.Address == email && strings.Contains(email, "@")
}

func ParsePagination(r *http.Request) (PaginationParams, error) {
    params := PaginationParams{
        Page:  1,
        Limit: 50,
    }

    query := r.URL.Query()

    if value := query.Get("page"); value != "" {
        page, err := strconv.ParseInt(value, 10, 64)
        if err != nil || page < 1 || page > 1_000_000 {
            return params, errors.New("page must be between 1 and 1000000")
        }
        params.Page = page
    }

    if value := query.Get("limit"); value != "" {
        limit, err := strconv.ParseInt(value, 10, 64)
        if err != nil || limit < 1 || limit > 100 {
            return params, errors.New("limit must be between 1 and 100")
        }
        params.Limit = limit
    }

    params.Skip = (params.Page - 1) * params.Limit

    return params, nil
}