package httpx

import (
	"net"
	"net/http"
	"strings"
)

// ClientIP returns the caller's IP. Forwarded headers are trusted only when
// the direct peer is inside one of the configured proxy CIDRs.
func ClientIP(r *http.Request, trustedProxyCIDRs []string) string {
	peer := remoteIP(r.RemoteAddr)
	if peer == "" {
		return r.RemoteAddr
	}
	if !ipInCIDRs(peer, trustedProxyCIDRs) {
		return peer
	}
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		for _, part := range strings.Split(xff, ",") {
			if ip := net.ParseIP(strings.TrimSpace(part)); ip != nil {
				return ip.String()
			}
		}
	}
	if realIP := net.ParseIP(strings.TrimSpace(r.Header.Get("X-Real-IP"))); realIP != nil {
		return realIP.String()
	}
	return peer
}

func remoteIP(remoteAddr string) string {
	host, _, err := net.SplitHostPort(remoteAddr)
	if err != nil {
		host = remoteAddr
	}
	ip := net.ParseIP(strings.TrimSpace(host))
	if ip == nil {
		return ""
	}
	return ip.String()
}

func ipInCIDRs(ipStr string, cidrs []string) bool {
	ip := net.ParseIP(ipStr)
	if ip == nil {
		return false
	}
	for _, raw := range cidrs {
		_, network, err := net.ParseCIDR(strings.TrimSpace(raw))
		if err == nil && network.Contains(ip) {
			return true
		}
	}
	return false
}
