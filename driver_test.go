package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestDiscoverCollectReadOnlyValues(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.Header.Get("x-auth-token") != "authorized-session" || r.Header.Get("custNumber") != "cust-9" {
			http.Error(w, "unauthorized", 401)
			return
		}
		var body map[string]any
		if r.Body != nil {
			_ = json.NewDecoder(r.Body).Decode(&body)
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/ucs/ma/zt/eleCustNumber/queryBindEleUsers":
			_, _ = w.Write([]byte(`{"sta":"00","data":[{"bindingId":"acct-1","eleCustNumber":"123456","areaCode":"440100","eleAddress":"广州"}]}`))
		case "/ucs/ma/zt/charge/queryUserAccountNumberSurplus":
			if body["eleCustId"] != "acct-1" || body["areaCode"] != "440100" {
				http.Error(w, "bad request", 400)
				return
			}
			_, _ = w.Write([]byte(`{"sta":"00","data":[{"balance":"18.75","arrears":0}]}`))
		case "/ucs/ma/zt/charge/queryDayElectricByMPointYesterday":
			_, _ = w.Write([]byte(`{"sta":"00","data":{"power":"3.25"}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	cfg := map[string]any{"source_id": "test", "auth_token": "authorized-session", "cust_number": "cust-9"}
	c := &csgClient{http: srv.Client(), base: srv.URL + "/ucs/ma/zt/"}
	devices, err := discoverFrom(context.Background(), c, cfg)
	if err != nil || len(devices) != 1 || devices[0].ID != "acct-1" {
		t.Fatalf("discover = %#v, %v", devices, err)
	}
	readings, err := collectFrom(context.Background(), c, cfg)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]float64{"balance_yuan": 18.75, "arrears_yuan": 0, "yesterday_kwh": 3.25}
	for key, value := range want {
		if readings["acct-1"][key] != value {
			t.Errorf("%s = %#v, want %v", key, readings["acct-1"][key], value)
		}
	}
}

func TestRejectMissingCredentialsAndBadResponses(t *testing.T) {
	if _, err := Discover(context.Background(), map[string]any{"source_id": "x"}); err == nil {
		t.Fatal("missing session was accepted")
	}
	for _, response := range []string{`{"sta":"04","message":"expired"}`, `[]`, `{"sta":"00","data":{"list":"invalid"}}`} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte(response)) }))
		c := &csgClient{http: srv.Client(), base: srv.URL + "/"}
		_, err := c.accounts(context.Background(), map[string]any{"auth_token": "a", "cust_number": "b"})
		srv.Close()
		if err == nil {
			t.Errorf("accepted bad response %s", response)
		}
	}
}

func TestNoFabricatedReadings(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/eleCustNumber/queryBindEleUsers" {
			_, _ = w.Write([]byte(`{"sta":"00","data":[{"bindingId":"acct-1","eleCustNumber":"1","areaCode":"440100"}]}`))
			return
		}
		_, _ = w.Write([]byte(`{"sta":"00","data":null}`))
	}))
	defer srv.Close()
	c := &csgClient{http: srv.Client(), base: srv.URL + "/"}
	if got, err := collectFrom(context.Background(), c, map[string]any{"auth_token": "a", "cust_number": "b"}); err == nil || got != nil {
		t.Fatalf("empty live payload became readings: %#v, %v", got, err)
	}
}
