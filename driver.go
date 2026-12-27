// SPDX-License-Identifier: Apache-2.0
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
	"strings"
	"time"
)

// Disallow redirects so an API response cannot forward session headers.
func readReply(client *http.Client, req *http.Request, limit int64, target any) error {
	local := *client
	local.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	reply, err := local.Do(req)
	if err != nil {
		return errors.New("查询失败，请检查服务地址与网络连接")
	}
	defer reply.Body.Close()
	if reply.StatusCode != http.StatusOK {
		return fmt.Errorf("查询返回 HTTP %d", reply.StatusCode)
	}
	payload, err := io.ReadAll(io.LimitReader(reply.Body, limit+1))
	if err != nil || int64(len(payload)) > limit {
		return errors.New("无法完整读取账户数据")
	}
	if json.Unmarshal(payload, target) != nil {
		return errors.New("账户响应格式不正确")
	}
	return nil
}

// A missing reading must never be reported as zero.
func measure(dest map[string]any, key string, raw json.RawMessage) {
	var number json.Number
	if json.Unmarshal(raw, &number) != nil {
		return
	}
	n, err := number.Float64()
	if err == nil && !math.IsInf(n, 0) && !math.IsNaN(n) {
		dest[key] = n
	}
}

const csgBaseURL = "https://95598.csg.cn/ucs/ma/zt/"

type csgClient struct {
	base string
	http *http.Client
}
type subscriber struct {
	BindingID     string
	AreaCode      string
	EleCustNumber string
	EleAddress    string
}

func Schema() map[string]any {
	fields := map[string]any{
		"source_id": map[string]any{"type": "string", "title": "接入点编号", "minLength": 1},
	}
	for field, title := range map[string]string{"auth_token": "南网在线会话令牌", "cust_number": "客户编号"} {
		fields[field] = map[string]any{"type": "string", "title": title, "writeOnly": true, "format": "password", "minLength": 1}
	}
	addTestProperties(fields)
	return map[string]any{"type": "object", "properties": fields, "required": []string{"source_id", "auth_token", "cust_number"}}
}

func session(cfg map[string]any) (*csgClient, error) {
	addr, err := csgEndpoint(cfg)
	if err != nil {
		return nil, err
	}
	return &csgClient{base: strings.TrimRight(addr, "/") + "/", http: &http.Client{Timeout: 12 * time.Second}}, nil
}

func (c *csgClient) query(ctx context.Context, cfg map[string]any, path string, input map[string]string, target any) error {
	token, customer := value(cfg, "auth_token"), value(cfg, "cust_number")
	if strings.TrimSpace(token) == "" || strings.TrimSpace(customer) == "" {
		return errors.New("请填写南网在线会话令牌与客户编号")
	}
	data, err := json.Marshal(input)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.base+path, bytes.NewReader(data))
	if err != nil {
		return err
	}
	req.Header.Set("x-auth-token", token)
	req.Header.Set("custNumber", customer)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	var answer struct {
		Sta  string
		Data json.RawMessage
	}
	if err := readReply(c.http, req, 1<<20, &answer); err != nil {
		return err
	}
	if answer.Sta != "00" {
		return errors.New("南网查询未成功，请确认会话和户号权限")
	}
	if json.Unmarshal(answer.Data, target) != nil {
		return errors.New("返回的用电数据格式不正确")
	}
	return nil
}

func (c *csgClient) accounts(ctx context.Context, cfg map[string]any) ([]subscriber, error) {
	var all []subscriber
	if err := c.query(ctx, cfg, "eleCustNumber/queryBindEleUsers", map[string]string{}, &all); err != nil {
		return nil, err
	}
	valid := all[:0]
	for _, s := range all {
		if strings.TrimSpace(s.BindingID) != "" && strings.TrimSpace(s.AreaCode) != "" {
			valid = append(valid, s)
		}
	}
	if len(valid) == 0 {
		return nil, errors.New("没有可查询的绑定户号")
	}
	return valid, nil
}

func Discover(ctx context.Context, cfg map[string]any) ([]Device, error) {
	c, err := session(cfg)
	if err != nil {
		return nil, err
	}
	return discoverFrom(ctx, c, cfg)
}

func discoverFrom(ctx context.Context, c *csgClient, cfg map[string]any) ([]Device, error) {
	all, err := c.accounts(ctx, cfg)
	if err != nil {
		return nil, err
	}
	devices := make([]Device, 0, len(all))
	for _, s := range all {
		label := s.EleCustNumber
		if label == "" {
			label = s.BindingID
		}
		if s.EleAddress != "" {
			label += " · " + s.EleAddress
		}
		devices = append(devices, Device{ID: s.BindingID, Name: "南方电网 " + label, Description: "南网在线用电户号"})
	}
	return devices, nil
}

func Collect(ctx context.Context, cfg map[string]any) (map[string]map[string]any, error) {
	c, err := session(cfg)
	if err != nil {
		return nil, err
	}
	return collectFrom(ctx, c, cfg)
}

func collectFrom(ctx context.Context, c *csgClient, cfg map[string]any) (map[string]map[string]any, error) {
	all, err := c.accounts(ctx, cfg)
	if err != nil {
		return nil, err
	}
	readings := make(map[string]map[string]any)
	for _, s := range all {
		if id := value(cfg, "remote_id"); id != "" && id != s.BindingID {
			continue
		}
		params := map[string]string{"areaCode": s.AreaCode, "eleCustId": s.BindingID}
		fields := make(map[string]any)
		var amounts []struct{ Balance, Arrears json.RawMessage }
		if err := c.query(ctx, cfg, "charge/queryUserAccountNumberSurplus", params, &amounts); err == nil && len(amounts) > 0 {
			measure(fields, "balance_yuan", amounts[0].Balance)
			measure(fields, "arrears_yuan", amounts[0].Arrears)
		}
		var usage struct{ Power json.RawMessage }
		if err := c.query(ctx, cfg, "charge/queryDayElectricByMPointYesterday", params, &usage); err == nil {
			measure(fields, "yesterday_kwh", usage.Power)
		}
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if len(fields) > 0 {
			readings[s.BindingID] = fields
		}
	}
	if len(readings) == 0 {
		return nil, errors.New("没有可用的南网账户读数")
	}
	return readings, nil
}
