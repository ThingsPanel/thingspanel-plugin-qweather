//go:build tpsim

package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCollectAgainstTPSimHTTPFixture(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/weather/v1/current/39.90/116.40" {
			t.Errorf("unexpected path %s", r.URL.Path)
		}
		if r.Header.Get("X-QW-Api-Key") != "simulator-key" {
			t.Errorf("missing API key header")
		}
		_, _ = w.Write([]byte(`{"code":"200","validTime":"2026-12-27T12:00+08:00","temperature":{"value":26.4},"humidity":{"value":0.58}}`))
	}))
	defer server.Close()
	cfg := map[string]any{"api_key": "simulator-key", "api_host": strings.TrimPrefix(server.URL, "http://"), "latitude": 39.9, "longitude": 116.4}
	got, err := Collect(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	if got["39.90,116.40"]["temperature_c"] != 26.4 {
		t.Fatalf("unexpected readings: %#v", got)
	}
	if got["39.90,116.40"]["humidity_percent"].(float64) < 57.99 {
		t.Fatalf("humidity was not normalized: %#v", got)
	}
}
