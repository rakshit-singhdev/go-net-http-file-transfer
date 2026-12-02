package helpers

import (
	"net"
	"net/http/httptest"
	"testing"
)

func TestGetClientIP(t *testing.T) {
	_, trustedNetwork, _ := net.ParseCIDR("10.0.0.0/8")
	trustedProxies := []*net.IPNet{trustedNetwork}

	tests := []struct {
		name           string
		remoteAddr     string
		forwardedFor   string
		expectedClient string
	}{
		{
			name:           "direct request",
			remoteAddr:     "192.168.1.10:5000",
			expectedClient: "192.168.1.10",
		},
		{
			name:           "trusted proxy",
			remoteAddr:     "10.0.0.5:8080",
			forwardedFor:   "203.0.113.10",
			expectedClient: "203.0.113.10",
		},
		{
			name:           "untrusted proxy cannot spoof IP",
			remoteAddr:     "192.168.1.10:5000",
			forwardedFor:   "203.0.113.10",
			expectedClient: "192.168.1.10",
		},
		{
			name:           "trusted proxy with multiple hops",
			remoteAddr:     "10.0.0.5:8080",
			forwardedFor:   "203.0.113.10, 10.0.0.2",
			expectedClient: "203.0.113.10",
		},
		{
			name:           "invalid forwarded IP",
			remoteAddr:     "10.0.0.5:8080",
			forwardedFor:   "invalid-ip",
			expectedClient: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", "/", nil)
			req.RemoteAddr = tt.remoteAddr
			req.Header.Set("X-Forwarded-For", tt.forwardedFor)

			got := GetClientIP(req, trustedProxies)

			if got != tt.expectedClient {
				t.Errorf("expected %s, got %s", tt.expectedClient, got)
			}
		})
	}
}
