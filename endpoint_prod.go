//go:build !tpsim

package main

import (
	"errors"
	"net/url"
	"strings"
)

func addTestProperties(map[string]any) {}

func csgEndpoint(cfg map[string]any) (string, error) {
	if strings.TrimSpace(value(cfg, "test_base_url")) != "" {
		return "", errors.New("test_base_url 仅在显式 tpsim 构建中可用")
	}
	u, err := url.Parse(csgBaseURL)
	if err != nil || u.Scheme != "https" || u.Host != "95598.csg.cn" {
		return "", errors.New("南网生产端点配置无效")
	}
	return csgBaseURL, nil
}
