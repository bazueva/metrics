package grpc

import (
	"context"
	"net"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func TestCheckGRPCIP(t *testing.T) {
	t.Parallel()

	_, ipv4Subnet, err := net.ParseCIDR("192.168.1.0/24")
	require.NoError(t, err)

	_, ipv6Subnet, err := net.ParseCIDR("::1/128")
	require.NoError(t, err)

	createContext := func(ips ...string) context.Context {
		return metadata.NewIncomingContext(
			t.Context(),
			metadata.MD{"x-real-ip": ips},
		)
	}

	tests := []struct {
		name          string
		trustedSubnet *net.IPNet
		ctx           context.Context
		wantCode      codes.Code
	}{
		{
			name:     "without trusted subnet",
			ctx:      t.Context(),
			wantCode: codes.OK,
		},
		{
			name:          "allowed IPv4",
			trustedSubnet: ipv4Subnet,
			ctx:           createContext("192.168.1.10"),
			wantCode:      codes.OK,
		},
		{
			name:          "allowed IPv6",
			trustedSubnet: ipv6Subnet,
			ctx:           createContext("::1"),
			wantCode:      codes.OK,
		},
		{
			name:          "IP outside trusted subnet",
			trustedSubnet: ipv4Subnet,
			ctx:           createContext("192.168.2.10"),
			wantCode:      codes.PermissionDenied,
		},
		{
			name:          "missing IP",
			trustedSubnet: ipv4Subnet,
			ctx:           context.Background(),
			wantCode:      codes.PermissionDenied,
		},
		{
			name:          "invalid IP",
			trustedSubnet: ipv4Subnet,
			ctx:           createContext("invalid-ip"),
			wantCode:      codes.PermissionDenied,
		},
		{
			name:          "multiple IPs",
			trustedSubnet: ipv4Subnet,
			ctx:           createContext("192.168.1.10", "192.168.1.20"),
			wantCode:      codes.PermissionDenied,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			handlerCalled := false

			interceptor := CheckGRPCIP(tt.trustedSubnet)

			_, err := interceptor(
				tt.ctx,
				nil,
				nil,
				func(_ context.Context, _ any) (any, error) {
					handlerCalled = true
					return nil, nil
				},
			)

			assert.Equal(t, tt.wantCode, status.Code(err))
			assert.Equal(t, tt.wantCode == codes.OK, handlerCalled)
		})
	}
}
