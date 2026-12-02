package config

import (
	"fmt"
	"net"
	"os"
	"strings"
	"time"

	"file-sharing-server/helpers"
)

type Config struct {
	TrustedProxies  []*net.IPNet
	FileTTL         time.Duration
	CleanupInterval time.Duration
	CleanupTimeout  time.Duration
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
		FileTTL: helpers.ParseDuration(
			os.Getenv("FILE_TTL"),
			30*time.Second,
		),
		CleanupInterval: helpers.ParseDuration(
			os.Getenv("CLEANUP_INTERVAL"),
			time.Minute,
		),
		CleanupTimeout: helpers.ParseDuration(
			os.Getenv("CLEANUP_TIMEOUT"),
			30*time.Second,
		),
	}, nil
}
