//go:build !tpsim

package main

import "testing"

func TestProductionAPIBaseIsHTTPSOnly(t *testing.T) {
	base, err := apiBase("weather.example.com")
	if err != nil || base != "https://weather.example.com" {
		t.Fatalf("base=%q err=%v", base, err)
	}
	for _, host := range []string{"http://weather.example.com", "weather.example.com:8081", "weather.example.com/path"} {
		if _, err := apiBase(host); err == nil {
			t.Errorf("accepted unsafe production host %q", host)
		}
	}
}
