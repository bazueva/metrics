package helpers

import (
	"net"
	"net/url"
	"strings"
	"time"
)

func LocalIPForServer(serverAddr string) (net.IP, error) {
	if strings.Contains(serverAddr, "://") {
		serverURL, err := url.Parse(serverAddr)
		if err != nil {
			return nil, err
		}

		serverAddr = serverURL.Host
	}

	conn, err := net.DialTimeout("udp", serverAddr, time.Second)
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	return conn.LocalAddr().(*net.UDPAddr).IP, nil
}
