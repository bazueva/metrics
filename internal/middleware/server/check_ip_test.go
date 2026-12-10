package server

import (
	"net"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCheckIP(t *testing.T) {
	t.Parallel()

	_, ipv4Subnet, err := net.ParseCIDR("192.0.2.0/24")
	require.NoError(t, err)

	_, ipv6Subnet, err := net.ParseCIDR("::1/128")
	require.NoError(t, err)

	type test struct {
		name          string
		trustedSubnet *net.IPNet
		remoteAddr    string
		realIP        string
		wantStatus    int
		wantCalled    bool
	}

	tests := []test{
		{
			name:       "without trusted subnet",
			wantStatus: http.StatusOK,
			wantCalled: true,
		},
		{
			name:          "allowed IPv4",
			trustedSubnet: ipv4Subnet,
			remoteAddr:    "192.0.2.10:12345",
			wantStatus:    http.StatusOK,
			wantCalled:    true,
		},
		{
			name:          "allowed IPv6",
			trustedSubnet: ipv6Subnet,
			remoteAddr:    "[::1]:12345",
			wantStatus:    http.StatusOK,
			wantCalled:    true,
		},
		{
			name:          "IP outside trusted subnet",
			trustedSubnet: ipv4Subnet,
			remoteAddr:    "198.51.100.10:12345",
			wantStatus:    http.StatusForbidden,
		},
		{
			name:          "invalid IP",
			trustedSubnet: ipv4Subnet,
			remoteAddr:    "invalid-ip:12345",
			wantStatus:    http.StatusForbidden,
		},
		{
			name:          "missing remote address",
			trustedSubnet: ipv4Subnet,
			wantStatus:    http.StatusForbidden,
		},
		{
			name:          "invalid remote address format",
			trustedSubnet: ipv4Subnet,
			remoteAddr:    "192.0.2.10",
			wantStatus:    http.StatusForbidden,
		},
		{
			name:          "spoofed allowed IP in header",
			trustedSubnet: ipv4Subnet,
			remoteAddr:    "198.51.100.10:12345",
			realIP:        "192.0.2.10",
			wantStatus:    http.StatusForbidden,
		},
		{
			name:          "spoofed forbidden IP in header",
			trustedSubnet: ipv4Subnet,
			remoteAddr:    "192.0.2.10:12345",
			realIP:        "198.51.100.10",
			wantStatus:    http.StatusOK,
			wantCalled:    true,
		},
		{
			name:          "allowed header IP without remote address",
			trustedSubnet: ipv4Subnet,
			realIP:        "192.0.2.10",
			wantStatus:    http.StatusForbidden,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			request := httptest.NewRequest(http.MethodPost, "/updates/", nil)
			request.RemoteAddr = tt.remoteAddr

			if tt.realIP != "" {
				request.Header.Set("X-Real-IP", tt.realIP)
			}

			responseWriter := httptest.NewRecorder()
			called := false

			handler := CheckIP(tt.trustedSubnet)(http.HandlerFunc(
				func(w http.ResponseWriter, _ *http.Request) {
					called = true
					w.WriteHeader(http.StatusOK)
				},
			))

			handler.ServeHTTP(responseWriter, request)

			assert.Equal(t, tt.wantStatus, responseWriter.Code)
			assert.Equal(t, tt.wantCalled, called)
		})
	}
}
