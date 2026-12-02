package handlers

import (
	"errors"
	"log"
	"mime"
	"net/http"

	"file-sharing-server/services"
)

// Download godoc
//
//	@Summary		Download a file
//	@Description	Streams the file content as an attachment. Supports HTTP Range requests.
//	@Tags			files
//	@Produce		octet-stream
//	@Param			id	path		string	true	"File ID"
//	@Param			Range	header		string	false	"Byte range in the form bytes=start-end"
//	@Success		200	{file}		binary
//	@Success		206	{file}		binary	"Partial file content"
//	@Header			200	{string}	Content-Disposition	"Attachment filename"
//	@Header			206	{string}	Content-Disposition	"Attachment filename"
//	@Header			206	{string}	Content-Range		"The requested byte range"
//	@Failure		404	{object}	ErrorResponse	"File not found"
//	@Failure		416	{object}	ErrorResponse	"Requested range not satisfiable"
//	@Failure		500	{object}	ErrorResponse	"Unable to download file"
//	@Router			/api/files/{id}/download [get]
func (h *FileHandler) Download(
	w http.ResponseWriter,
	r *http.Request,
) {
	id := r.PathValue("id")

	file, content, err := h.fileServices.OpenDownload(
		r.Context(),
		id,
	)

	if err != nil {
		if errors.Is(err, services.ErrFileNotFound) {
			WriteError(w, http.StatusNotFound, "FILE_NOT_FOUND", "File not found")
			return
		}

		log.Println("Download error:", err)
		WriteError(w, http.StatusInternalServerError, "FILE_DOWNLOAD_FAILED", "Unable to download file")
		return
	}

	defer content.Close()

	contentType := file.ContentType
	if contentType == "" {
		contentType = "application/octet-stream"
	}

	w.Header().Set("Content-Type", contentType)

	w.Header().Set(
		"Content-Disposition",
		mime.FormatMediaType("attachment", map[string]string{
			"filename": file.OriginalName,
		}),
	)

	http.ServeContent(
		&rangeErrorResponseWriter{ResponseWriter: w},
		r,
		file.OriginalName,
		file.CreatedAt,
		content,
	)
}

type rangeErrorResponseWriter struct {
	http.ResponseWriter
	wroteRangeError bool
}

func (w *rangeErrorResponseWriter) WriteHeader(status int) {
	if status == http.StatusRequestedRangeNotSatisfiable {
		w.wroteRangeError = true
		WriteError(w.ResponseWriter, status, "RANGE_NOT_SATISFIABLE", "Requested range not satisfiable")
		return
	}

	w.ResponseWriter.WriteHeader(status)
}

func (w *rangeErrorResponseWriter) Write(data []byte) (int, error) {
	if w.wroteRangeError {
		return len(data), nil
	}

	return w.ResponseWriter.Write(data)
}
