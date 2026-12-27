package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const (
	defaultAPIHost  = "api.qweather.com"
	requestTimeout  = 10 * time.Second
	maxResponseSize = 1 << 20
)

// Schema describes the authorized QWeather account and the one location this connector reads.
func Schema() map[string]any {
	return map[string]any{
		"type":     "object",
		"title":    "和风天气当前实况",
		"required": []string{"api_key", "latitude", "longitude"},
		"properties": map[string]any{
			"api_key":       map[string]any{"type": "string", "title": "和风天气 API Key", "format": "password", "minLength": 1},
			"api_host":      map[string]any{"type": "string", "title": "专属 API Host（可留空）", "default": defaultAPIHost},
			"latitude":      map[string]any{"type": "number", "title": "纬度", "minimum": -90, "maximum": 90},
			"longitude":     map[string]any{"type": "number", "title": "经度", "minimum": -180, "maximum": 180},
			"location_name": map[string]any{"type": "string", "title": "地点名称（可选）"},
		},
	}
}

// Discover exposes exactly one configured location as a read-only device.
func Discover(ctx context.Context, cfg map[string]any) ([]Device, error) {
	if err := validateConfig(cfg); err != nil {
		return nil, err
	}
	lat, _ := number(cfg["latitude"])
	lon, _ := number(cfg["longitude"])
	id := coordinatesID(lat, lon)
	name := strings.TrimSpace(value(cfg, "location_name"))
	if name == "" {
		name = "天气实况 " + id
	}
	return []Device{{ID: id, Name: name, Description: "和风天气当前实况（只读）"}}, nil
}

// Collect reads QWeather v1 current conditions. It returns an error for HTTP, API,
// schema, or range failures and never substitutes example or cached values.
func Collect(ctx context.Context, cfg map[string]any) (map[string]map[string]any, error) {
	if err := validateConfig(cfg); err != nil {
		return nil, err
	}
	lat, _ := number(cfg["latitude"])
	lon, _ := number(cfg["longitude"])
	host := strings.TrimSpace(value(cfg, "api_host"))
	if host == "" {
		host = defaultAPIHost
	}
	base, err := apiBase(host)
	if err != nil {
		return nil, err
	}
	path := fmt.Sprintf("%s/weather/v1/current/%s/%s?localTime=true&lang=zh", base, formatCoord(lat), formatCoord(lon))
	callCtx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	client := &http.Client{Timeout: requestTimeout}
	body, err := qweatherGet(callCtx, client, path, strings.TrimSpace(value(cfg, "api_key")))
	if err != nil {
		return nil, err
	}
	reading, err := parseCurrent(body)
	if err != nil {
		return nil, err
	}
	return map[string]map[string]any{coordinatesID(lat, lon): reading}, nil
}

func validateConfig(cfg map[string]any) error {
	if strings.TrimSpace(value(cfg, "api_key")) == "" {
		return errors.New("api_key is required")
	}
	lat, ok := number(cfg["latitude"])
	if !ok || math.IsNaN(lat) || math.IsInf(lat, 0) || lat < -90 || lat > 90 {
		return errors.New("latitude must be a finite number from -90 to 90")
	}
	lon, ok := number(cfg["longitude"])
	if !ok || math.IsNaN(lon) || math.IsInf(lon, 0) || lon < -180 || lon > 180 {
		return errors.New("longitude must be a finite number from -180 to 180")
	}
	return nil
}

func qweatherGet(ctx context.Context, client *http.Client, endpoint, key string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("build QWeather request: %w", err)
	}
	req.Header.Set("X-QW-Api-Key", key)
	req.Header.Set("Accept", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("QWeather request failed: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseSize+1))
	if err != nil {
		return nil, fmt.Errorf("read QWeather response: %w", err)
	}
	if len(body) > maxResponseSize {
		return nil, errors.New("QWeather response exceeds 1 MiB limit")
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("QWeather returned HTTP %d", resp.StatusCode)
	}
	return body, nil
}

type qValue struct {
	Value json.RawMessage `json:"value"`
}
type currentResponse struct {
	Code        string `json:"code"`
	ValidTime   string `json:"validTime"`
	Temperature qValue `json:"temperature"`
	FeelsLike   qValue `json:"feelsLike"`
	Humidity    qValue `json:"humidity"`
	CloudCover  qValue `json:"cloudCover"`
	Pressure    qValue `json:"pressure"`
	Wind        struct {
		Speed     qValue `json:"speed"`
		Direction struct {
			Degree qValue `json:"degree"`
		} `json:"direction"`
	} `json:"wind"`
}

func parseCurrent(body []byte) (map[string]any, error) {
	var r currentResponse
	if err := json.Unmarshal(body, &r); err != nil {
		return nil, fmt.Errorf("invalid QWeather JSON: %w", err)
	}
	if r.Code != "200" {
		return nil, fmt.Errorf("QWeather API returned code %s", r.Code)
	}
	temp, err := rawNumber(r.Temperature.Value, "temperature", -100, 70)
	if err != nil {
		return nil, err
	}
	out := map[string]any{"temperature_c": temp}
	fields := []struct {
		name     string
		raw      json.RawMessage
		min, max float64
	}{
		{"feels_like_c", r.FeelsLike.Value, -120, 100},
		{"humidity_percent", r.Humidity.Value, 0, 1},
		{"cloud_cover_percent", r.CloudCover.Value, 0, 1},
		{"pressure_hpa", r.Pressure.Value, 0, 1500},
		{"wind_speed_mps", r.Wind.Speed.Value, 0, 200},
		{"wind_direction_deg", r.Wind.Direction.Degree.Value, 0, 360},
	}
	for _, f := range fields {
		if len(f.raw) == 0 || string(f.raw) == "null" {
			continue
		}
		v, e := rawNumber(f.raw, f.name, f.min, f.max)
		if e != nil {
			return nil, e
		}
		if f.name == "humidity_percent" || f.name == "cloud_cover_percent" {
			v *= 100
		}
		out[f.name] = v
	}
	if r.ValidTime != "" {
		out["valid_time"] = r.ValidTime
	}
	return out, nil
}

func rawNumber(raw json.RawMessage, field string, min, max float64) (float64, error) {
	if len(raw) == 0 {
		return 0, fmt.Errorf("QWeather response missing %s", field)
	}
	var v float64
	if err := json.Unmarshal(raw, &v); err != nil {
		var s string
		if json.Unmarshal(raw, &s) != nil {
			return 0, fmt.Errorf("QWeather %s is not numeric", field)
		}
		var e error
		v, e = strconv.ParseFloat(strings.TrimSpace(s), 64)
		if e != nil {
			return 0, fmt.Errorf("QWeather %s is not numeric", field)
		}
	}
	if math.IsNaN(v) || math.IsInf(v, 0) || v < min || v > max {
		return 0, fmt.Errorf("QWeather %s is outside the accepted range", field)
	}
	return v, nil
}

func number(v any) (float64, bool) {
	switch n := v.(type) {
	case float64:
		return n, true
	case float32:
		return float64(n), true
	case int:
		return float64(n), true
	case json.Number:
		f, err := n.Float64()
		return f, err == nil
	case string:
		f, err := strconv.ParseFloat(strings.TrimSpace(n), 64)
		return f, err == nil
	default:
		return 0, false
	}
}
func formatCoord(v float64) string          { return strconv.FormatFloat(v, 'f', 2, 64) }
func coordinatesID(lat, lon float64) string { return formatCoord(lat) + "," + formatCoord(lon) }
