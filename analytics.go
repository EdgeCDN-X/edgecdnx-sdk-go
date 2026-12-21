package edgecdnx

import (
	"context"
	"net/http"
	"net/url"
	"time"
)

// AnalyticsOptions specifies optional inclusive start and exclusive end times.
// The API supplies defaults for omitted values.
type AnalyticsOptions struct {
	From *time.Time
	To   *time.Time
}

func analyticsPath(path string, opts AnalyticsOptions) string {
	query := url.Values{}
	if opts.From != nil {
		query.Set("from", opts.From.Format(time.RFC3339Nano))
	}
	if opts.To != nil {
		query.Set("to", opts.To.Format(time.RFC3339Nano))
	}
	if encoded := query.Encode(); encoded != "" {
		return path + "?" + encoded
	}
	return path
}

type ServiceTraffic struct {
	Requests              int64    `json:"requests"`
	BodyBytesSent         int64    `json:"bodyBytesSent"`
	UpstreamBytesReceived int64    `json:"upstreamBytesReceived"`
	UpstreamBytesSent     int64    `json:"upstreamBytesSent"`
	CacheHits             int64    `json:"cacheHits"`
	CacheMisses           int64    `json:"cacheMisses"`
	CacheHitRatio         *float64 `json:"cacheHitRatio"`
	CacheMissRatio        *float64 `json:"cacheMissRatio"`
}

type ServiceTrafficPoint struct {
	Time time.Time `json:"time"`
	ServiceTraffic
}

type ServiceLocationTraffic struct {
	Location string `json:"location"`
	ServiceTraffic
}

type ServiceAnalytics struct {
	Service                 string                   `json:"service"`
	From                    time.Time                `json:"from"`
	To                      time.Time                `json:"to"`
	IntervalSeconds         int64                    `json:"intervalSeconds"`
	SourceResolutionSeconds int64                    `json:"sourceResolutionSeconds"`
	Summary                 ServiceTraffic           `json:"summary"`
	Series                  []ServiceTrafficPoint    `json:"series"`
	Locations               []ServiceLocationTraffic `json:"locations"`
}

type DNSTraffic struct {
	Requests           int64    `json:"requests"`
	ResponseBytes      int64    `json:"responseBytes"`
	ErrorResponses     int64    `json:"errorResponses"`
	TruncatedResponses int64    `json:"truncatedResponses"`
	MeanLatencySeconds *float64 `json:"meanLatencySeconds"`
	MaxLatencySeconds  *float64 `json:"maxLatencySeconds"`
}

type DNSTrafficPoint struct {
	Time time.Time `json:"time"`
	DNSTraffic
}

type DNSBreakdown struct {
	Name string `json:"name"`
	DNSTraffic
}

type DNSAnalytics struct {
	Zone                    string            `json:"zone"`
	FQDN                    string            `json:"fqdn,omitempty"`
	Qtype                   string            `json:"qtype,omitempty"`
	From                    time.Time         `json:"from"`
	To                      time.Time         `json:"to"`
	IntervalSeconds         int64             `json:"intervalSeconds"`
	SourceResolutionSeconds int64             `json:"sourceResolutionSeconds"`
	Summary                 DNSTraffic        `json:"summary"`
	Series                  []DNSTrafficPoint `json:"series"`
	Locations               []DNSBreakdown    `json:"locations"`
	QueryTypes              []DNSBreakdown    `json:"queryTypes"`
	ResponseCodes           []DNSBreakdown    `json:"responseCodes"`
	Domains                 []DNSBreakdown    `json:"domains"`
}

// Analytics returns traffic analytics for a service.
func (s *ServicesService) Analytics(ctx context.Context, projectID, serviceID string, opts AnalyticsOptions) (*ServiceAnalytics, error) {
	result := &ServiceAnalytics{}
	path := analyticsPath(servicePath(projectID, serviceID)+"/analytics", opts)
	if err := s.client.do(ctx, http.MethodGet, path, nil, result); err != nil {
		return nil, err
	}
	return result, nil
}

// Analytics returns DNS analytics for a zone.
func (s *ZonesService) Analytics(ctx context.Context, projectID, zoneID string, opts AnalyticsOptions) (*DNSAnalytics, error) {
	result := &DNSAnalytics{}
	path := analyticsPath(zonesPath(projectID)+"/"+pathEscape(zoneID)+"/analytics", opts)
	if err := s.client.do(ctx, http.MethodGet, path, nil, result); err != nil {
		return nil, err
	}
	return result, nil
}

// Analytics returns DNS analytics for a DNS endpoint.
func (s *DNSRecordsService) Analytics(ctx context.Context, projectID, zoneID, recordID string, opts AnalyticsOptions) (*DNSAnalytics, error) {
	result := &DNSAnalytics{}
	path := analyticsPath(dnsRecordsPath(projectID, zoneID)+"/"+pathEscape(recordID)+"/analytics", opts)
	if err := s.client.do(ctx, http.MethodGet, path, nil, result); err != nil {
		return nil, err
	}
	return result, nil
}
