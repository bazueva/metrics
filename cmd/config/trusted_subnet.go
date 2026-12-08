package config

import (
	"fmt"
	"net"
)

type TrustedSubnet struct {
	Network *net.IPNet
}

func (s *TrustedSubnet) Set(value string) error {
	if value == "" {
		s.Network = nil
		return nil
	}

	_, network, err := net.ParseCIDR(value)
	if err != nil {
		return fmt.Errorf("неверный формат trusted_subnet %q: %w", value, err)
	}

	s.Network = network
	return nil
}

func (s *TrustedSubnet) String() string {
	if s.Network == nil {
		return ""
	}
	return s.Network.String()
}

func (s *TrustedSubnet) UnmarshalText(text []byte) error {
	return s.Set(string(text))
}
