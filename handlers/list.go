package handlers

import (
	"encoding/json"
	"file-sharing-server/middleware"
	"log"
	"net/http"
	"strconv"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// List godoc
//
//	@Summary	List files
//	@Description	Returns files owned by the authenticated user, ordered by newest first.
//	@Tags		files
//	@Produce	json
//	@Security	BearerAuth
//	@Param		page	query		int	false	"Page number (1-based)"			default(1)	minimum(1)
//	@Param		limit	query		int	false	"Items per page (max 100)"	default(50)	minimum(1)	maximum(100)
//	@Success	200		{object}	ListResponse
//	@Failure	401		{object}	ErrorResponse	"Unauthorized"
//	@Failure	500		{object}	ErrorResponse	"Unable to retrieve files"
//	@Router		/api/files [get]
func (h *FileHandler) List(w http.ResponseWriter, r *http.Request) {
	limit := int64(50)
	page := int64(1)

	if value := r.URL.Query().Get("limit"); value != "" {
		parsed, err := strconv.ParseInt(value, 10, 64)
		if err == nil && parsed > 0 {
			limit = parsed
		}
	}
	ownerID, ok := r.Context().Value(
		middleware.UserIDContextKey,
	).(bson.ObjectID)

	if !ok {
		WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Unauthorized")
		return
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

	files, err := h.fileServices.ListFiles(
		r.Context(),
		ownerID,
		limit,
		skip,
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
			Page:  page,
			Limit: limit,
			Count: len(files),
		},
	}

	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Println("List response encoding error:", err)
	}
}
