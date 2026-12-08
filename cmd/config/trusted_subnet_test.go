package config

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTrustedSubnet_Set(t *testing.T) {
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
			var subnet TrustedSubnet
			if tt.initial != "" {
				require.NoError(t, subnet.Set(tt.initial))
			}

			err := subnet.Set(tt.value)
			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}

			assert.Equal(t, tt.want, subnet.String())
			if tt.want == "" {
				assert.Nil(t, subnet.Network)
			}
		})
	}
}

func TestTrustedSubnet_UnmarshalText(t *testing.T) {
	var subnet TrustedSubnet
	require.NoError(t, subnet.UnmarshalText([]byte("192.0.2.42/24")))
	assert.Equal(t, "192.0.2.0/24", subnet.String())
}

func TestTrustedSubnet_JSON(t *testing.T) {
	var subnet TrustedSubnet
	require.NoError(t, json.Unmarshal([]byte(`"192.0.2.42/24"`), &subnet))
	assert.Equal(t, "192.0.2.0/24", subnet.String())
}
