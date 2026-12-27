//go:build !tpsim

package main

import (
	"fmt"
	"net"
	"strings"
)

func apiBase(host string) (string, error) {
	host = strings.TrimSpace(strings.TrimSuffix(host, "/"))
	if host == "" || strings.Contains(host, "://") || strings.ContainsAny(host, "/?#@") {
		return "", fmt.Errorf("api_host must be a hostname, without a URL scheme or path")
	}
	if _, _, err := net.SplitHostPort(host); err == nil {
		return "", fmt.Errorf("api_host must not include a port in production")
	}
	return "https://" + host, nil
}
