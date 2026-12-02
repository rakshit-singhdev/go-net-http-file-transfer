package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
)

// AdminListFiles godoc
//
// @Summary List all files
// @Description Returns files belonging to all users. Admin access required.
// @Tags admin
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(50)
// @Success 200 {object} ListResponse
// @Failure 401 {object} ErrorResponse "Unauthorized"
// @Failure 403 {object} ErrorResponse "Admin access required"
// @Failure 500 {object} ErrorResponse "Unable to retrieve files"
// @Router /api/admin/files [get]
func (h *FileHandler) AdminListFiles(w http.ResponseWriter, r *http.Request) {
	limit := int64(50)
	page := int64(1)

	if value := r.URL.Query().Get("limit"); value != "" {
		parsed, err := strconv.ParseInt(value, 10, 64)
		if err == nil && parsed > 0 {
			limit = parsed
		}
	}

	if limit > 100 {
		limit = 100
	}

	if value := r.URL.Query().Get("page"); value != "" {
		parsed, err := strconv.ParseInt(value, 10, 64)
		if err == nil && parsed > 0 && parsed <= 1_000_000 {
			page = parsed
		}
	}

	skip := (page - 1) * limit

	files, err := h.fileServices.ListAllFiles(
		r.Context(),
		limit,
		skip,
	)
	if err != nil {
		log.Println("Admin list files error:", err)
		WriteError(w, http.StatusInternalServerError, "FILE_LIST_FAILED", "Unable to retrieve files")
		return
	}

	response := ListResponse{
		Files: files,
		Pagination: Pagination{
			Page:  page,
			Limit: limit,
			Count: len(files),
		},
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Println("Admin list response encoding error:", err)
	}
}
