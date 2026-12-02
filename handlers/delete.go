package handlers

import (
	"errors"
	"log"
	"net/http"

	"file-sharing-server/middleware"
	"file-sharing-server/services"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// Delete godoc
//
//	@Summary	Delete a file
//	@Description	Deletes a file owned by the authenticated user.
//	@Tags		files
//	@Produce	json
//	@Security	BearerAuth
//	@Param		id	path	string	true	"File ID"
//	@Success	204	"File deleted"
//	@Failure	401	{string}	string	"Missing or invalid bearer token"
//	@Failure	404	{string}	string	"File not found"
//	@Failure	500	{string}	string	"Unable to delete file"
//	@Router		/api/files/{id} [delete]
func (h *FileHandler) Delete(w http.ResponseWriter, r *http.Request) {

	ownerID, ok := r.Context().Value(
		middleware.UserIDContextKey,
	).(bson.ObjectID)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	id := r.PathValue("id")

	if err := h.fileServices.DeleteFileByOwner(r.Context(), id, ownerID); err != nil {
		if errors.Is(err, services.ErrFileNotFound) {
			http.Error(w, "File not found", http.StatusNotFound)
			return
		}

		log.Println("Delete error:", err)
		http.Error(w, "Unable to delete file", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// AdminDeleteFile godoc
//
//	@Summary	Delete any file
//	@Description	Allows an administrator to delete any file.
//	@Tags		admin
//	@Produce	json
//	@Security	BearerAuth
//	@Param		id	path	string	true	"File ID"
//	@Success	204	"File deleted"
//	@Failure	401	{string}	string	"Missing or invalid bearer token"
//	@Failure	403	{string}	string	"Admin access required"
//	@Failure	404	{string}	string	"File not found"
//	@Failure	500	{string}	string	"Unable to delete file"
//	@Router		/api/admin/files/{id} [delete]
func (h *FileHandler) AdminDeleteFile(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	if err := h.fileServices.DeleteFile(r.Context(), id); err != nil {
		if errors.Is(err, services.ErrFileNotFound) {
			http.Error(w, "File not found", http.StatusNotFound)
			return
		}

		log.Println("Admin delete error:", err)
		http.Error(w, "Unable to delete file", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
