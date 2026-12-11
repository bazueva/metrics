package config

import (
	"fmt"
	"net"
)

type TrustedSubnet string

func (s *TrustedSubnet) Set(value string) error {
	if value == "" {
		*s = ""
		return nil
	}

	_, network, err := net.ParseCIDR(value)
	if err != nil {
		return fmt.Errorf("неверный формат trusted_subnet %q: %w", value, err)
	}

	*s = TrustedSubnet(network.String())

	return nil
}

func (s *TrustedSubnet) String() string {
	if s == nil {
		return ""
	}

	return string(*s)
}

func (s *TrustedSubnet) UnmarshalText(text []byte) error {
	return s.Set(string(text))
}

func (s *TrustedSubnet) Network() (*net.IPNet, error) {
	if s == nil || *s == "" {
		return nil, nil
	}

	_, network, err := net.ParseCIDR(string(*s))
	return network, err
}
