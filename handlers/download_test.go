package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRangeErrorResponseWriterUsesWriteError(t *testing.T) {
	recorder := httptest.NewRecorder()
	writer := &rangeErrorResponseWriter{ResponseWriter: recorder}

	writer.WriteHeader(http.StatusRequestedRangeNotSatisfiable)
	if _, err := writer.Write([]byte("standard library error")); err != nil {
		t.Fatalf("Write() error = %v", err)
	}

	if recorder.Code != http.StatusRequestedRangeNotSatisfiable {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusRequestedRangeNotSatisfiable)
	}
	if contentType := recorder.Header().Get("Content-Type"); contentType != "application/json" {
		t.Fatalf("Content-Type = %q, want application/json", contentType)
	}

	var response ErrorResponse
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if response.Error.Code != "RANGE_NOT_SATISFIABLE" {
		t.Errorf("error code = %q, want RANGE_NOT_SATISFIABLE", response.Error.Code)
	}
}
