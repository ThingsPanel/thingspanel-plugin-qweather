//go:build tpsim

package main

import (
	"fmt"
	"net"
	"strings"
)

// The tpsim-only build permits plain HTTP for the local simulator. Production builds
// have no route to this scheme override and always use HTTPS.
func apiBase(host string) (string, error) {
	host = strings.TrimSpace(strings.TrimSuffix(host, "/"))
	if host == "" || strings.Contains(host, "://") || strings.ContainsAny(host, "/?#@") {
		return "", fmt.Errorf("api_host must be a hostname, without a URL scheme or path")
	}
	if _, _, err := net.SplitHostPort(host); err != nil {
		return "", fmt.Errorf("tpsim api_host must include simulator port")
	}
	return "http://" + host, nil
}
