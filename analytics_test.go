package edgecdnx

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"testing"
	"time"
)

func TestAnalyticsEndpoints(t *testing.T) {
	ctx := context.Background()
	from := time.Date(2026, 12, 1, 10, 0, 0, 0, time.FixedZone("CET", 3600))
	to := from.Add(3 * time.Hour)
	opts := AnalyticsOptions{From: &from, To: &to}
	dnsResponse := json.RawMessage(`{"zone":"example.com.","fqdn":"www.example.com.","qtype":"A","from":"2026-12-01T09:00:00Z","to":"2026-12-01T12:00:00Z","intervalSeconds":300,"sourceResolutionSeconds":300,"summary":{"requests":4,"meanLatencySeconds":null,"maxLatencySeconds":0.1},"series":[{"time":"2026-12-01T09:00:00Z","requests":4}],"locations":[{"name":"fra","requests":4}],"queryTypes":[],"responseCodes":[],"domains":[]}`)
	serviceResponse := json.RawMessage(`{"service":"tenant/cdn","from":"2026-12-01T09:00:00Z","to":"2026-12-01T12:00:00Z","intervalSeconds":300,"sourceResolutionSeconds":0,"summary":{"requests":6,"cacheHits":3,"cacheMisses":1,"cacheHitRatio":0.75,"cacheMissRatio":0.25},"series":[{"time":"2026-12-01T09:00:00Z","requests":6}],"locations":[{"location":"fra","requests":6}]}`)
	for _, tc := range []struct {
		name     string
		path     string
		response json.RawMessage
		call     func(*testing.T, *Client) error
	}{
		{"service", "/project/proj/services/cdn/analytics", serviceResponse, func(t *testing.T, c *Client) error {
			got, err := c.Services.Analytics(ctx, "proj", "cdn", opts)
			if err == nil && (got.Service != "tenant/cdn" || got.Summary.CacheHitRatio == nil || *got.Summary.CacheHitRatio != 0.75 || len(got.Series) != 1 || got.Series[0].Requests != 6 || got.Locations[0].Location != "fra") {
				t.Fatalf("service analytics = %+v", got)
			}
			return err
		}},
		{"zone", "/project/proj/zones/example.com/analytics", dnsResponse, func(t *testing.T, c *Client) error {
			got, err := c.Zones.Analytics(ctx, "proj", "example.com", opts)
			if err == nil && (got.Zone != "example.com." || got.Summary.MeanLatencySeconds != nil || got.Summary.MaxLatencySeconds == nil || *got.Summary.MaxLatencySeconds != 0.1 || got.Series[0].Requests != 4) {
				t.Fatalf("zone analytics = %+v", got)
			}
			return err
		}},
		{"record", "/project/proj/zones/example.com/dns-endpoints/www-a/analytics", dnsResponse, func(t *testing.T, c *Client) error {
			got, err := c.DNSRecords.Analytics(ctx, "proj", "example.com", "www-a", opts)
			if err == nil && (got.FQDN != "www.example.com." || got.Qtype != "A" || got.Locations[0].Name != "fra") {
				t.Fatalf("record analytics = %+v", got)
			}
			return err
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var rec recordedRequest
			client := newTestClient(t, http.StatusOK, tc.response, &rec)
			if err := tc.call(t, client); err != nil {
				t.Fatal(err)
			}
			values, err := url.ParseQuery(rec.Query)
			if err != nil {
				t.Fatal(err)
			}
			if rec.Method != http.MethodGet || rec.Path != tc.path || values.Get("from") != from.Format(time.RFC3339Nano) || values.Get("to") != to.Format(time.RFC3339Nano) {
				t.Fatalf("request = %s %s?%s", rec.Method, rec.Path, rec.Query)
			}
		})
	}
}

func TestAnalyticsDefaultsAndAPIError(t *testing.T) {
	var rec recordedRequest
	client := newTestClient(t, http.StatusOK, json.RawMessage(`{"zone":"example.com."}`), &rec)
	if _, err := client.Zones.Analytics(context.Background(), "proj", "example.com", AnalyticsOptions{}); err != nil {
		t.Fatal(err)
	}
	if rec.Query != "" {
		t.Fatalf("default query = %q", rec.Query)
	}
	client = newTestClient(t, http.StatusUnprocessableEntity, map[string]string{"error": "wildcard unavailable"}, &rec)
	_, err := client.DNSRecords.Analytics(context.Background(), "proj", "example.com", "wildcard", AnalyticsOptions{})
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("analytics error = %v", err)
	}
}
