package httpresponse

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestWriteError(t *testing.T) {
	recorder := httptest.NewRecorder()

	WriteError(recorder, http.StatusNotFound, "FILE_NOT_FOUND", "File not found")

	if recorder.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusNotFound)
	}
	if contentType := recorder.Header().Get("Content-Type"); contentType != "application/json" {
		t.Fatalf("Content-Type = %q, want application/json", contentType)
	}

	var response ErrorResponse
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if response.Success {
		t.Error("Success = true, want false")
	}
	if response.Error.Code != "FILE_NOT_FOUND" {
		t.Errorf("error code = %q, want FILE_NOT_FOUND", response.Error.Code)
	}
	if response.Error.Message != "File not found" {
		t.Errorf("error message = %q, want File not found", response.Error.Message)
	}
}
