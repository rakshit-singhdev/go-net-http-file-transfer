package handlers

import (
	"encoding/json"
	"file-sharing-server/middleware"
	"log"
	"net/http"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// List godoc
//
//	@Summary	List files
//	@Description	Returns files owned by the authenticated user, ordered by newest first.
//	@Tags		files
//	@Produce	json
//	@Security	BearerAuth
//	@Param		page	query		int	false	"Page number (1-based)"			default(1)	minimum(1)	maximum(1000000)
//	@Param		limit	query		int	false	"Items per page (max 100)"	default(50)	minimum(1)	maximum(100)
//	@Success	200		{object}	ListResponse
//	@Failure	400		{object}	ErrorResponse	"Invalid pagination parameter"
//	@Failure	401		{object}	ErrorResponse	"Unauthorized"
//	@Failure	500		{object}	ErrorResponse	"Unable to retrieve files"
//	@Router		/api/files [get]
func (h *FileHandler) List(w http.ResponseWriter, r *http.Request) {
	ownerID, ok := r.Context().Value(
		middleware.UserIDContextKey,
	).(bson.ObjectID)
	if !ok {
		WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Unauthorized")
		return
	}

	pagination, err := ParsePagination(r)
	if err != nil {
		WriteError(w, http.StatusBadRequest, "INVALID_PAGINATION", err.Error())
		return
	}

	files, err := h.fileServices.ListFiles(
		r.Context(),
		ownerID,
		pagination.Limit,
		pagination.Skip,
	)

	if err != nil {
		log.Println("List files error:", err)
		WriteError(w, http.StatusInternalServerError, "FILE_LIST_FAILED", "Unable to retrieve files")
		return
	}

	w.Header().Set("Content-Type", "application/json")

	response := ListResponse{
		Files: files,
		Pagination: Pagination{
			Page:  pagination.Page,
			Limit: pagination.Limit,
			Count: len(files),
		},
	}

	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Println("List response encoding error:", err)
	}
}
