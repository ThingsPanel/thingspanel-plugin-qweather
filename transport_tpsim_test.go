//go:build tpsim

package main

import "testing"

func TestTPSimAPIBaseAllowsSimulatorHTTPOnly(t *testing.T) {
	base, err := apiBase("sim-qweather:8081")
	if err != nil || base != "http://sim-qweather:8081" {
		t.Fatalf("base=%q err=%v", base, err)
	}
	if _, err := apiBase("sim-qweather"); err == nil {
		t.Fatal("simulator host without explicit port accepted")
	}
}
