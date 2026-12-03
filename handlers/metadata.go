package handlers

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"file-sharing-server/middleware"
	"file-sharing-server/services"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// GetMetadata godoc
//
//	@Summary	Get file metadata
//	@Description	Returns metadata for a file owned by the authenticated user.
//	@Tags		files
//	@Produce	json
//	@Security	BearerAuth
//	@Param		id	path		string	true	"File ID"
//	@Success	200	{object}	MetadataResponse
//	@Failure	401	{object}	ErrorResponse	"Unauthorized"
//	@Failure	404	{object}	ErrorResponse	"File not found"
//	@Failure	500	{object}	ErrorResponse	"Unable to retrieve file metadata"
//	@Router		/api/files/{id} [get]
func (h *FileHandler) GetMetadata(
	w http.ResponseWriter,
	r *http.Request,
) {
	ownerID, ok := r.Context().Value(
		middleware.UserIDContextKey,
	).(bson.ObjectID)
	if !ok {
		WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Unauthorized")
		return
	}

	id := r.PathValue("id")

	file, err := h.fileServices.GetMetadataByOwner(r.Context(), id, ownerID)
	if err != nil {
		if errors.Is(err, services.ErrFileNotFound) {
			WriteError(w, http.StatusNotFound, "FILE_NOT_FOUND", "File not found")
			return
		}

		WriteError(w, http.StatusInternalServerError, "FILE_METADATA_FAILED", "Unable to retrieve file metadata")
		return
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(MetadataResponse{
		File: file,
	}); err != nil {
		return
	}
}

// AdminGetMetadata godoc
//
//	@Summary	Get any file's metadata
//	@Description	Returns metadata for any file. Admin access required.
//	@Tags		admin
//	@Produce	json
//	@Security	BearerAuth
//	@Param		id	path		string	true	"File ID"
//	@Success	200	{object}	MetadataResponse
//	@Failure	401	{object}	ErrorResponse	"Unauthorized"
//	@Failure	403	{object}	ErrorResponse	"Admin access required"
//	@Failure	404	{object}	ErrorResponse	"File not found"
//	@Failure	500	{object}	ErrorResponse	"Unable to retrieve file metadata"
//	@Router		/api/admin/files/{id} [get]
func (h *FileHandler) AdminGetMetadata(
	w http.ResponseWriter,
	r *http.Request,
) {
	id := r.PathValue("id")

	file, err := h.fileServices.GetMetadata(r.Context(), id)
	if err != nil {
		if errors.Is(err, services.ErrFileNotFound) {
			WriteError(w, http.StatusNotFound, "FILE_NOT_FOUND", "File not found")
			return
		}

		log.Println("Admin metadata error:", err)
		WriteError(
			w,
			http.StatusInternalServerError,
			"FILE_METADATA_FAILED",
			"Unable to retrieve file metadata",
		)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(MetadataResponse{
		File: file,
	}); err != nil {
		log.Println("Admin metadata response error:", err)
	}
}

func ParseObjectID(r *http.Request, param string) (bson.ObjectID, error) {
	id, err := bson.ObjectIDFromHex(r.PathValue(param))
	if err != nil {
		return bson.NilObjectID, errors.New("invalid resource ID")
	}

	return id, nil
}
