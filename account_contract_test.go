// SPDX-License-Identifier: Apache-2.0
package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAccountRedirectIsRejected(t *testing.T) {
	second := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { t.Error("account request followed a redirect") }))
	defer second.Close()
	first := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, second.URL, http.StatusTemporaryRedirect)
	}))
	defer first.Close()
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, first.URL, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := readReply(first.Client(), req, 4096, new(any)); err == nil {
		t.Fatal("accepted redirect")
	}
}

func TestMeterRequestsUseBindingAndPreserveZero(t *testing.T) {
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]string
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
			return
		}
		if r.URL.Path == "/eleCustNumber/queryBindEleUsers" {
			if len(body) != 0 {
				t.Error("unexpected account filters")
			}
			w.Write([]byte(`{"sta":"00","data":[{"bindingId":"b1","areaCode":"001"}]}`))
			return
		}
		if body["areaCode"] != "001" || body["eleCustId"] != "b1" {
			t.Error("incorrect account selection")
		}
		switch r.URL.Path {
		case "/charge/queryUserAccountNumberSurplus":
			w.Write([]byte(`{"sta":"00","data":[{"balance":null,"arrears":"0.00"}]}`))
		case "/charge/queryDayElectricByMPointYesterday":
			w.Write([]byte(`{"sta":"00","data":{"power":"NaN"}}`))
		default:
			t.Error("unexpected request")
		}
	}))
	defer api.Close()
	c := &csgClient{base: api.URL + "/", http: api.Client()}
	got, err := collectFrom(context.Background(), c, map[string]any{"auth_token": "demo", "cust_number": "test"})
	if err != nil || len(got["b1"]) != 1 || got["b1"]["arrears_yuan"] != float64(0) {
		t.Fatalf("unexpected metrics %v, %v", got, err)
	}
}
