package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const validConfigJSON = `{"api_key":"key-not-for-logs","latitude":39.9,"longitude":116.4}`

func validConfig(t *testing.T) map[string]any {
	t.Helper()
	var cfg map[string]any
	if err := json.Unmarshal([]byte(validConfigJSON), &cfg); err != nil {
		t.Fatal(err)
	}
	return cfg
}

func TestSchemaAndDiscover(t *testing.T) {
	s := Schema()
	props := s["properties"].(map[string]any)
	if props["api_key"].(map[string]any)["format"] != "password" {
		t.Fatal("API key must be a password field")
	}
	devices, err := Discover(context.Background(), validConfig(t))
	if err != nil {
		t.Fatal(err)
	}
	if len(devices) != 1 || devices[0].ID != "39.90,116.40" {
		t.Fatalf("unexpected devices: %#v", devices)
	}
	if _, err := Discover(context.Background(), map[string]any{"api_key": "key", "latitude": 91.0, "longitude": 0.0}); err == nil {
		t.Fatal("out-of-range latitude accepted")
	}
}

func TestParseCurrent(t *testing.T) {
	body := `{"code":"200","validTime":"2026-12-27T12:00+08:00","temperature":{"value":26.4},"feelsLike":{"value":27.1},"humidity":{"value":0.58},"cloudCover":{"value":0.25},"pressure":{"value":1008.2},"wind":{"speed":{"value":3.4},"direction":{"degree":{"value":135}}}}`
	got, err := parseCurrent([]byte(body))
	if err != nil {
		t.Fatal(err)
	}
	if got["temperature_c"] != 26.4 || got["humidity_percent"].(float64) < 57.99 || got["humidity_percent"].(float64) > 58.01 {
		t.Fatalf("values were unexpectedly transformed or invented: %#v", got)
	}
	if _, ok := got["valid_time"]; !ok {
		t.Fatal("valid time missing")
	}
}

func TestParseCurrentRejectsErrorsAndInvalidData(t *testing.T) {
	for _, body := range []string{
		`{"code":"401","temperature":{"value":1}}`,
		`{"code":"200","temperature":{"value":999}}`,
		`{"code":"200","temperature":{"value":"NaN"}}`,
		`not-json`,
	} {
		if _, err := parseCurrent([]byte(body)); err == nil {
			t.Errorf("accepted invalid response %s", body)
		}
	}
}

func TestQWeatherGetRequiresSuccessfulHTTPAndUsesHeader(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-QW-Api-Key") != "secret" {
			t.Errorf("missing auth header")
		}
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte("denied"))
	}))
	defer server.Close()
	if _, err := qweatherGet(context.Background(), server.Client(), server.URL, "secret"); err == nil || !strings.Contains(err.Error(), "HTTP 401") {
		t.Fatalf("expected HTTP error, got %v", err)
	}
}
