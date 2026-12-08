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
	_, subnet, err := net.ParseCIDR("192.0.2.0/24")
	require.NoError(t, err)

	type test struct {
		name          string
		trustedSubnet *net.IPNet
		realIP        string
		wantStatus    int
		wantCalled    bool
	}

	tests := []test{
		{
			name:       "no trusted subnet and no header",
			wantStatus: http.StatusOK,
			wantCalled: true,
		},
		{
			name:          "IP within trusted subnet",
			trustedSubnet: subnet,
			realIP:        "192.0.2.10",
			wantStatus:    http.StatusOK,
			wantCalled:    true,
		},
		{
			name:          "IP outside trusted subnet",
			trustedSubnet: subnet,
			realIP:        "198.51.100.10",
			wantStatus:    http.StatusForbidden,
		},
		{
			name:          "invalid IP",
			trustedSubnet: subnet,
			realIP:        "invalid-ip",
			wantStatus:    http.StatusForbidden,
		},
		{
			name:          "missing header with trusted subnet",
			trustedSubnet: subnet,
			wantStatus:    http.StatusForbidden,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodPost, "/updates/", nil)
			if tt.realIP != "" {
				request.Header.Set("X-Real-IP", tt.realIP)
			}

			responseWriter := httptest.NewRecorder()
			called := false
			handler := CheckIP(tt.trustedSubnet)(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				called = true
				w.WriteHeader(http.StatusOK)
			}))

			handler.ServeHTTP(responseWriter, request)

			assert.Equal(t, tt.wantStatus, responseWriter.Code)
			assert.Equal(t, tt.wantCalled, called)
		})
	}
}
