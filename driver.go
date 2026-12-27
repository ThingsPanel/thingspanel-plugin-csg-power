package main

import (
	"bytes"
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
	"unicode/utf8"
)

const csgBaseURL = "https://95598.csg.cn/ucs/ma/zt/"

func Schema() map[string]any {
	properties := map[string]any{
		"source_id":   map[string]any{"type": "string", "title": "接入点唯一编号", "minLength": 1},
		"auth_token":  map[string]any{"type": "string", "title": "南网在线已授权会话令牌", "format": "password", "minLength": 1},
		"cust_number": map[string]any{"type": "string", "title": "客户编号", "format": "password", "minLength": 1},
	}
	addTestProperties(properties)
	return map[string]any{"type": "object", "required": []string{"source_id", "auth_token", "cust_number"}, "properties": properties}
}

type csgClient struct {
	http *http.Client
	base string
}

func newCSGClient(cfg map[string]any) (*csgClient, error) {
	base, err := csgEndpoint(cfg)
	if err != nil {
		return nil, err
	}
	return &csgClient{http: &http.Client{Timeout: 12 * time.Second}, base: strings.TrimRight(base, "/") + "/"}, nil
}

func (c *csgClient) post(ctx context.Context, path string, body any, cfg map[string]any) (map[string]any, error) {
	encoded, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("encode request: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.base+path, strings.NewReader(string(encoded)))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "Mozilla/5.0 (iPhone; CPU iPhone OS 16_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko)")
	req.Header.Set("x-auth-token", value(cfg, "auth_token"))
	req.Header.Set("custNumber", value(cfg, "cust_number"))
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("南网只读请求失败: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("南网接口 HTTP 状态异常: %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20+1))
	if err != nil {
		return nil, fmt.Errorf("读取南网响应失败: %w", err)
	}
	if len(data) > 1<<20 {
		return nil, errors.New("南网响应超过 1 MiB 限制")
	}
	start, end := bytes.IndexByte(data, '{'), bytes.LastIndexByte(data, '}')
	if start < 0 || end < start {
		return nil, errors.New("南网响应中没有 JSON 对象")
	}
	var root map[string]any
	if err := json.Unmarshal(data[start:end+1], &root); err != nil {
		return nil, fmt.Errorf("南网响应 JSON 无效: %w", err)
	}
	if root == nil {
		return nil, errors.New("南网响应必须是 JSON 对象")
	}
	sta := text(root["sta"])
	if sta != "00" {
		return nil, fmt.Errorf("南网接口返回错误状态 sta=%q", sta)
	}
	return root, nil
}

func (c *csgClient) accounts(ctx context.Context, cfg map[string]any) ([]map[string]any, error) {
	root, err := c.post(ctx, "eleCustNumber/queryBindEleUsers", map[string]any{}, cfg)
	if err != nil {
		return nil, err
	}
	data, ok := root["data"]
	if !ok || data == nil {
		return nil, errors.New("南网户号响应缺少 data")
	}
	var rows []any
	switch d := data.(type) {
	case []any:
		rows = d
	case map[string]any:
		var good bool
		rows, good = d["list"].([]any)
		if !good {
			return nil, errors.New("南网户号响应缺少 list 数组")
		}
	default:
		return nil, errors.New("南网户号响应结构无效")
	}
	out := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		m, ok := row.(map[string]any)
		if !ok {
			return nil, errors.New("南网户号条目结构无效")
		}
		id := text(first(m, "bindingId", "eleCustId", "customerId"))
		account := text(first(m, "eleCustNumber", "eleCustNo", "accountNumber"))
		if id == "" && account == "" {
			continue
		}
		if id == "" {
			id = account
		}
		if account == "" {
			account = id
		}
		out = append(out, map[string]any{"id": id, "account": account, "area": text(m["areaCode"]), "address": text(first(m, "eleAddress", "address"))})
	}
	seen := map[string]bool{}
	for _, account := range out {
		id := account["id"].(string)
		if !utf8.ValidString(id) || seen[id] {
			return nil, errors.New("南网户号响应含重复或无效 remote id")
		}
		seen[id] = true
	}
	return out, nil
}

func Discover(ctx context.Context, cfg map[string]any) ([]Device, error) {
	if err := validateConfig(cfg); err != nil {
		return nil, err
	}
	c, err := newCSGClient(cfg)
	if err != nil {
		return nil, err
	}
	return discoverFrom(ctx, c, cfg)
}

func discoverFrom(ctx context.Context, c *csgClient, cfg map[string]any) ([]Device, error) {
	accounts, err := c.accounts(ctx, cfg)
	if err != nil {
		return nil, err
	}
	devices := make([]Device, 0, len(accounts))
	for _, account := range accounts {
		name := account["account"].(string)
		if address := account["address"].(string); address != "" {
			name += " · " + address
		}
		devices = append(devices, Device{ID: account["id"].(string), Name: "南方电网 " + name, Description: "南网在线绑定用电户号，只读"})
	}
	return devices, nil
}

func Collect(ctx context.Context, cfg map[string]any) (map[string]map[string]any, error) {
	if err := validateConfig(cfg); err != nil {
		return nil, err
	}
	c, err := newCSGClient(cfg)
	if err != nil {
		return nil, err
	}
	return collectFrom(ctx, c, cfg)
}

func collectFrom(ctx context.Context, c *csgClient, cfg map[string]any) (map[string]map[string]any, error) {
	accounts, err := c.accounts(ctx, cfg)
	if err != nil {
		return nil, err
	}
	out := make(map[string]map[string]any, len(accounts))
	for _, account := range accounts {
		id, area := account["id"].(string), account["area"].(string)
		metrics := map[string]any{}
		if area != "" {
			body := map[string]any{"areaCode": area, "eleCustId": id}
			if root, e := c.post(ctx, "charge/queryUserAccountNumberSurplus", body, cfg); e == nil {
				if row, ok := firstRow(root["data"]); ok {
					putNumber(metrics, "balance_yuan", row["balance"])
					putNumber(metrics, "arrears_yuan", row["arrears"])
				}
			}
			if root, e := c.post(ctx, "charge/queryDayElectricByMPointYesterday", body, cfg); e == nil {
				if row, ok := firstRow(root["data"]); ok {
					putNumber(metrics, "yesterday_kwh", row["power"])
				} else {
					putNumber(metrics, "yesterday_kwh", root["data"])
				}
			}
		}
		if len(metrics) != 0 {
			out[id] = metrics
		}
	}
	if len(out) == 0 {
		return nil, errors.New("南网没有返回可用的数值读数")
	}
	return out, nil
}

func validateConfig(cfg map[string]any) error {
	for _, key := range []string{"source_id", "auth_token", "cust_number"} {
		if value(cfg, key) == "" {
			return fmt.Errorf("缺少必填配置 %s", key)
		}
	}
	return nil
}

func first(m map[string]any, keys ...string) any {
	for _, k := range keys {
		if v, ok := m[k]; ok && v != nil && text(v) != "" {
			return v
		}
	}
	return nil
}
func text(v any) string {
	switch x := v.(type) {
	case string:
		return strings.TrimSpace(x)
	case json.Number:
		return x.String()
	case float64:
		return strconv.FormatFloat(x, 'f', -1, 64)
	default:
		return ""
	}
}
func firstRow(v any) (map[string]any, bool) {
	switch x := v.(type) {
	case map[string]any:
		return x, true
	case []any:
		if len(x) > 0 {
			m, ok := x[0].(map[string]any)
			return m, ok
		}
	}
	return nil, false
}
func putNumber(dst map[string]any, key string, raw any) {
	var n float64
	switch v := raw.(type) {
	case float64:
		n = v
	case json.Number:
		n, _ = v.Float64()
	case string:
		parsed, err := strconv.ParseFloat(strings.TrimSpace(v), 64)
		if err != nil {
			return
		}
		n = parsed
	default:
		return
	}
	if !math.IsNaN(n) && !math.IsInf(n, 0) {
		dst[key] = n
	}
}
