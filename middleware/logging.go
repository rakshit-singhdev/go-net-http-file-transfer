
package middleware

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"log"
	"net"
	"net/http"
	"time"

	"file-sharing-server/helpers"
)

type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWriter) WriteHeader(statusCode int) {
	if rw.statusCode != 0 {
		return
	}

	rw.statusCode = statusCode
	rw.ResponseWriter.WriteHeader(statusCode)
}

func (rw *responseWriter) Write(data []byte) (int, error) {
	if rw.statusCode == 0 {
		rw.WriteHeader(http.StatusOK)
	}

	return rw.ResponseWriter.Write(data)
}

func (rw *responseWriter) Unwrap() http.ResponseWriter {
	return rw.ResponseWriter
}

func generateRequestID() string {
	id := make([]byte, 16)

	if _, err := rand.Read(id); err != nil {
		return "unavailable"
	}

	return hex.EncodeToString(id)
}

func LoggingMiddleware(
	trustedProxies []*net.IPNet,
) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			requestID := generateRequestID()

			w.Header().Set("X-Request-ID", requestID)

			rw := &responseWriter{
				ResponseWriter: w,
			}

			next.ServeHTTP(rw, r)

			if rw.statusCode == 0 {
				rw.statusCode = http.StatusOK
			}

			duration := time.Since(start)

			entry := map[string]interface{}{
				"time":       time.Now().UTC().Format(time.RFC3339Nano),
				"level":      "INFO",
				"message":    "HTTP request completed",
				"request_id": requestID,
				"method":     r.Method,
				"path":       r.URL.Path,
				"client_ip":  helpers.GetClientIP(r, trustedProxies),
				"status":     rw.statusCode,
				"duration_ms": float64(duration.Microseconds()) / 1000,
			}

			logData, err := json.Marshal(entry)
			if err != nil {
				log.Println("Unable to encode request log:", err)
				return
			}

			log.Println(string(logData))
		})
	}
}
