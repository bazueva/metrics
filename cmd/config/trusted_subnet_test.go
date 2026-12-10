package config

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTrustedSubnet_Set(t *testing.T) {
	t.Parallel()

	type test struct {
		name    string
		initial string
		value   string
		want    string
		wantErr bool
	}

	tests := []test{
		{
			name:  "IPv4 subnet",
			value: "192.0.2.42/24",
			want:  "192.0.2.0/24",
		},
		{
			name:  "IPv6 subnet",
			value: "2001:db8::42/64",
			want:  "2001:db8::/64",
		},
		{
			name:    "empty value clears subnet",
			initial: "192.0.2.0/24",
		},
		{
			name:    "invalid CIDR preserves subnet",
			initial: "192.0.2.0/24",
			value:   "192.0.2.42/33",
			want:    "192.0.2.0/24",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			subnet := TrustedSubnet(tt.initial)

			err := subnet.Set(tt.value)
			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}

			assert.Equal(t, TrustedSubnet(tt.want), subnet)
		})
	}
}

func TestTrustedSubnet_String(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		subnet *TrustedSubnet
		want   string
	}{
		{
			name:   "nil subnet",
			subnet: nil,
		},
		{
			name:   "empty subnet",
			subnet: new(TrustedSubnet("")),
		},
		{
			name:   "non-empty subnet",
			subnet: new(TrustedSubnet("192.0.2.0/24")),
			want:   "192.0.2.0/24",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.want, tt.subnet.String())
		})
	}
}

func TestTrustedSubnet_UnmarshalText(t *testing.T) {
	t.Parallel()

	var subnet TrustedSubnet

	require.NoError(t, subnet.UnmarshalText([]byte("192.0.2.42/24")))
	assert.Equal(t, TrustedSubnet("192.0.2.0/24"), subnet)
}

func TestTrustedSubnet_JSON(t *testing.T) {
	t.Parallel()

	var subnet TrustedSubnet

	require.NoError(t, json.Unmarshal([]byte(`"192.0.2.42/24"`), &subnet))
	assert.Equal(t, TrustedSubnet("192.0.2.0/24"), subnet)
}

func TestTrustedSubnet_Network(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		subnet  *TrustedSubnet
		want    string
		wantErr bool
	}{
		{
			name:   "nil subnet",
			subnet: nil,
		},
		{
			name:   "empty subnet",
			subnet: new(TrustedSubnet("")),
		},
		{
			name:   "IPv4 subnet",
			subnet: new(TrustedSubnet("192.0.2.0/24")),
			want:   "192.0.2.0/24",
		},
		{
			name:   "IPv6 subnet",
			subnet: new(TrustedSubnet("2001:db8::/64")),
			want:   "2001:db8::/64",
		},
		{
			name:    "invalid CIDR",
			subnet:  new(TrustedSubnet("192.0.2.0/33")),
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			network, err := tt.subnet.Network()
			if tt.wantErr {
				require.Error(t, err)
				assert.Nil(t, network)
				return
			}

			require.NoError(t, err)

			if tt.want == "" {
				assert.Nil(t, network)
				return
			}

			require.NotNil(t, network)
			assert.Equal(t, tt.want, network.String())
		})
	}
}
