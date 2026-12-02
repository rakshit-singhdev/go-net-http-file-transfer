package config

import (
	"fmt"
	"net"
	"os"
	"strings"
)

type Config struct {
	TrustedProxies []*net.IPNet
}

func parseTrustedProxies(value string) ([]*net.IPNet, error) {
	var proxies []*net.IPNet

	for _, entry := range strings.Split(value, ",") {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}

		// Support individual IP addresses.
		if ip := net.ParseIP(entry); ip != nil {
			if ip.To4() != nil {
				ip = ip.To4()
			}

			bits := 128
			if ip.To4() != nil {
				bits = 32
			}

			proxies = append(proxies, &net.IPNet{
				IP:   ip,
				Mask: net.CIDRMask(bits, bits),
			})
			continue
		}

		// Support CIDR ranges.
		_, network, err := net.ParseCIDR(entry)
		if err != nil {
			return nil, fmt.Errorf("invalid trusted proxy %q: %w", entry, err)
		}

		proxies = append(proxies, network)
	}

	return proxies, nil
}

func Load() (Config, error) {
	trustedProxies, err := parseTrustedProxies(
		os.Getenv("TRUSTED_PROXIES"),
	)
	if err != nil {
		return Config{}, err
	}

	return Config{
		TrustedProxies: trustedProxies,
	}, nil
}
