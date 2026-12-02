package helpers

import (
	"net"
	"net/http"
	"strings"
)

func GetLocalIPs() []string {
	interfaces, err := net.Interfaces()
	if err != nil {
		return nil
	}

	var ips []string

	for _, i := range interfaces {
		if i.Flags&net.FlagUp == 0 ||
			i.Flags&net.FlagLoopback != 0 ||
			i.Flags&net.FlagPointToPoint != 0 {
			continue
		}

		addrs, err := i.Addrs()
		if err != nil {
			continue
		}

		for _, addr := range addrs {
			ipNet, ok := addr.(*net.IPNet)
			if !ok {
				continue
			}

			ip := ipNet.IP.To4()

			if ip == nil || ip.IsLoopback() || ip.IsLinkLocalUnicast() {
				continue
			}

			ips = append(ips, ip.String())
		}
	}

	return ips
}

func GetClientIP(r *http.Request, trustedProxies []*net.IPNet) string {
	remoteIP := parseIP(r.RemoteAddr)
	if remoteIP == nil {
		return ""
	}

	if !isTrustedProxy(remoteIP, trustedProxies) {
		return remoteIP.String()
	}

	forwardedFor := r.Header.Get("X-Forwarded-For")
	if forwardedFor == "" {
		return remoteIP.String()
	}

	entries := strings.Split(forwardedFor, ",")
	ips := make([]net.IP, 0, len(entries))

	// Validate every forwarded IP.
	for _, entry := range entries {
		ip := net.ParseIP(strings.TrimSpace(entry))
		if ip == nil {
			return ""
		}

		ips = append(ips, ip)
	}

	// Walk from the nearest proxy towards the original client.
	currentIP := remoteIP

	for i := len(ips) - 1; i >= 0; i-- {
		if !isTrustedProxy(currentIP, trustedProxies) {
			break
		}

		currentIP = ips[i]
	}

	return currentIP.String()
}

func parseIP(address string) net.IP {
	ip := net.ParseIP(address)
	if ip != nil {
		return ip
	}

	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return nil
	}

	return net.ParseIP(host)
}

func isTrustedProxy(ip net.IP, trustedProxies []*net.IPNet) bool {
	for _, network := range trustedProxies {
		if network.Contains(ip) {
			return true
		}
	}

	return false
}
