//go:build tpsim

package main

import "testing"

func TestTpsimEndpointAllowsOnlySimulatorHostname(t *testing.T) {
	got, err := csgEndpoint(map[string]any{"test_base_url": "http://sim-csg-power:18095/ucs/ma/zt"})
	if err != nil || got != "http://sim-csg-power:18095/ucs/ma/zt" {
		t.Fatalf("simulator endpoint = %q, %v", got, err)
	}
	for _, raw := range []string{"http://example.com", "https://sim-csg-power:18095", "http://user@sim-csg-power:18095", "http://sim-csg-power:18095?x=1"} {
		if _, err := csgEndpoint(map[string]any{"test_base_url": raw}); err == nil {
			t.Errorf("accepted unsafe test endpoint %q", raw)
		}
	}
}
