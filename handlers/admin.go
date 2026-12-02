package handlers

import (
	"encoding/json"
	"log"
	"net/http"
)

// AdminListFiles godoc
//
// @Summary List all files
// @Description Returns files belonging to all users. Admin access required.
// @Tags admin
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number" default(1) minimum(1) maximum(1000000)
// @Param limit query int false "Items per page (max 100)" default(50) minimum(1) maximum(100)
// @Success 200 {object} ListResponse
// @Failure 400 {object} ErrorResponse "Invalid pagination parameter"
// @Failure 401 {object} ErrorResponse "Unauthorized"
// @Failure 403 {object} ErrorResponse "Admin access required"
// @Failure 500 {object} ErrorResponse "Unable to retrieve files"
// @Router /api/admin/files [get]
func (h *FileHandler) AdminListFiles(w http.ResponseWriter, r *http.Request) {
	pagination, err := ParsePagination(r)
	if err != nil {
		WriteError(w, http.StatusBadRequest, "INVALID_PAGINATION", err.Error())
		return
	}
	files, err := h.fileServices.ListAllFiles(
		r.Context(),
		pagination.Limit,
		pagination.Skip,
	)
	if err != nil {
		log.Println("Admin list files error:", err)
		WriteError(w, http.StatusInternalServerError, "FILE_LIST_FAILED", "Unable to retrieve files")
		return
	}

	response := ListResponse{
		Files: files,
		Pagination: Pagination{
			Page:  pagination.Page,
			Limit: pagination.Limit,
			Count: len(files),
		},
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Println("Admin list response encoding error:", err)
	}
}
