package metric

import (
	"net"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLocalIPForServer(t *testing.T) {
	type test struct {
		name       string
		serverAddr string
		wantIP     net.IP
		wantErr    bool
	}

	tests := []test{
		{
			name:       "IPv4 loopback",
			serverAddr: "http://127.0.0.1:8080",
			wantIP:     net.IPv4(127, 0, 0, 1),
		},
		{
			name:       "invalid URL",
			serverAddr: "http://[::1",
			wantErr:    true,
		},
		{
			name:       "missing port",
			serverAddr: "http://127.0.0.1",
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ip, err := localIPForServer(tt.serverAddr)
			if tt.wantErr {
				require.Error(t, err)
				assert.Nil(t, ip)
				return
			}

			require.NoError(t, err)
			assert.Truef(t, ip.Equal(tt.wantIP), "got IP %v, want %v", ip, tt.wantIP)
		})
	}
}
