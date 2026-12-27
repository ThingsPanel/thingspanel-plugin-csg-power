//go:build !tpsim

package main

import "testing"

func TestProductionEndpointIsPinnedAndRejectsOverride(t *testing.T) {
	got, err := csgEndpoint(map[string]any{})
	if err != nil || got != csgBaseURL {
		t.Fatalf("production endpoint = %q, %v", got, err)
	}
	if _, err := csgEndpoint(map[string]any{"test_base_url": "http://sim-csg-power:18095"}); err == nil {
		t.Fatal("production build accepted HTTP endpoint override")
	}
}
