package helpers

import (
	"net"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLocalIPForServer(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		serverAddr string
		want       net.IP
		wantErr    bool
	}{
		{
			name:       "HTTP address",
			serverAddr: "http://127.0.0.1:8080",
			want:       net.ParseIP("127.0.0.1"),
		},
		{
			name:       "gRPC address",
			serverAddr: "127.0.0.1:3200",
			want:       net.ParseIP("127.0.0.1"),
		},
		{
			name:       "address without port",
			serverAddr: "127.0.0.1",
			wantErr:    true,
		},
		{
			name:       "invalid URL",
			serverAddr: "http://%zz:8080",
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ip, err := LocalIPForServer(tt.serverAddr)

			if tt.wantErr {
				require.Error(t, err)
				assert.Nil(t, ip)
				return
			}

			require.NoError(t, err)
			assert.True(t, tt.want.Equal(ip))
		})
	}
}
