//go:build tpsim

package main

import (
	"fmt"
	"net/url"
	"strings"
)

func addTestProperties(properties map[string]any) {
	properties["test_base_url"] = map[string]any{"type": "string", "title": "模拟器地址（仅 tpsim 测试构建）"}
}

func csgEndpoint(cfg map[string]any) (string, error) {
	raw := strings.TrimSpace(value(cfg, "test_base_url"))
	if raw == "" {
		return csgBaseURL, nil
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "http" || u.Hostname() != "sim-csg-power" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return "", fmt.Errorf("tpsim 测试端点必须是 http://sim-csg-power[:端口]/... ")
	}
	return strings.TrimRight(raw, "/"), nil
}
