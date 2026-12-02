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
	remoteIP := net.ParseIP(r.RemoteAddr)

	if remoteIP == nil {
		host, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			return ""
		}
		remoteIP = net.ParseIP(host)
	}

	if remoteIP == nil {
		return ""
	}

	// Never trust forwarded headers from an untrusted connection.
	if !isTrustedProxy(remoteIP, trustedProxies) {
		return remoteIP.String()
	}

	forwardedFor := r.Header.Get("X-Forwarded-For")
	if forwardedFor == "" {
		return remoteIP.String()
	}

	ips := strings.Split(forwardedFor, ",")
	currentIP := remoteIP

	// Walk from the nearest proxy towards the original client.
	for i := len(ips) - 1; i >= 0; i-- {
		if !isTrustedProxy(currentIP, trustedProxies) {
			break
		}

		nextIP := net.ParseIP(strings.TrimSpace(ips[i]))
		if nextIP == nil {
			// Invalid forwarded entry: fail closed.
			return remoteIP.String()
		}

		currentIP = nextIP
	}

	return currentIP.String()
}

func isTrustedProxy(ip net.IP, trustedProxies []*net.IPNet) bool {
	for _, network := range trustedProxies {
		if network.Contains(ip) {
			return true
		}
	}

	return false
}
