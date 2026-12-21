package edgecdnx

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	v1alpha1 "github.com/EdgeCDN-X/edgecdnx-controller/api/v1alpha1"
)

// ServicesService manages CDN services within a project.
type ServicesService struct {
	client *Client
}

type StaticOrigin struct {
	Upstream   string `json:"upstream"`
	HostHeader string `json:"hostHeader"`
	Port       int    `json:"port"`
	Scheme     string `json:"scheme"`
}

type S3Origin struct {
	AwsSigsVersion int    `json:"awsSigsVersion"`
	S3AccessKeyID  string `json:"s3AccessKeyId"`
	S3SecretKey    string `json:"s3SecretKey"`
	S3BucketName   string `json:"s3BucketName"`
	S3Region       string `json:"s3Region"`
	S3Server       string `json:"s3Server"`
	S3ServerProto  string `json:"s3ServerProto"`
	S3ServerPort   int    `json:"s3ServerPort"`
	S3Style        string `json:"s3Style"`
}

type HostAlias struct {
	Name       string `json:"name"`
	TargetType string `json:"targetType,omitempty"`
}

type ServiceCacheKey struct {
	Headers     []string `json:"headers,omitempty"`
	QueryParams []string `json:"queryParams,omitempty"`
}

type PathRewrite struct {
	Pattern     string  `json:"pattern"`
	Replacement *string `json:"replacement"`
}

type ServicePath struct {
	Paths    []string       `json:"paths"`
	Rewrite  string         `json:"rewrite,omitempty"`
	Rewrites *[]PathRewrite `json:"rewrites,omitempty"`
}

type ServiceCORS struct {
	AllowedOrigins   []string  `json:"allowedOrigins,omitempty"`
	AllowedMethods   []string  `json:"allowedMethods,omitempty"`
	AllowedHeaders   *[]string `json:"allowedHeaders,omitempty"`
	AllowCredentials bool      `json:"allowCredentials,omitempty"`
}

// CreateServiceRequest is the payload for ServicesService.Create.
type CreateServiceRequest struct {
	Name              string          `json:"name"`
	OriginType        string          `json:"originType"`
	StaticOrigin      *StaticOrigin   `json:"staticOrigin,omitempty"`
	S3OriginSpec      *S3Origin       `json:"s3OriginSpec,omitempty"`
	Cache             string          `json:"cache"`
	HostAliases       []HostAlias     `json:"hostAliases,omitempty"`
	CacheKey          ServiceCacheKey `json:"cacheKey"`
	Path              *ServicePath    `json:"path,omitempty"`
	CORS              *ServiceCORS    `json:"cors,omitempty"`
	SignedURLsEnabled bool            `json:"signedUrlsEnabled"`
	WAFEnabled        bool            `json:"wafEnabled"`
}

// UpdateServiceRequest is the payload for ServicesService.Update.
type UpdateServiceRequest struct {
	Cache        string           `json:"cache,omitempty"`
	CacheKey     *ServiceCacheKey `json:"cacheKey,omitempty"`
	OriginType   string           `json:"originType,omitempty"`
	StaticOrigin *StaticOrigin    `json:"staticOrigin,omitempty"`
	S3OriginSpec *S3Origin        `json:"s3OriginSpec,omitempty"`
	WAFEnabled   *bool            `json:"wafEnabled,omitempty"`
	Path         *ServicePath     `json:"path,omitempty"`
	CORS         *ServiceCORS     `json:"cors,omitempty"`
}

type CertificateStatus struct {
	Name     string          `json:"name"`
	DNSNames []string        `json:"dnsNames"`
	Status   json.RawMessage `json:"status,omitempty"`
}

type ServiceStatus struct {
	ServiceID           string              `json:"serviceId"`
	CertificateStatus   json.RawMessage     `json:"certificateStatus,omitempty"`
	CertificateStatuses []CertificateStatus `json:"certificateStatuses"`
}

type CreateSigningKeyRequest struct {
	Name string `json:"name"`
}

type CachePurgeRequest struct {
	Description string `json:"description"`
}

func servicesPath(projectID string) string {
	return "/project/" + pathEscape(projectID) + "/services"
}

func servicePath(projectID, serviceID string) string {
	return servicesPath(projectID) + "/" + pathEscape(serviceID)
}

// List returns the project's services. Secrets are omitted by the API.
func (s *ServicesService) List(ctx context.Context, projectID string) ([]v1alpha1.Service, error) {
	var services []v1alpha1.Service
	if err := s.client.do(ctx, http.MethodGet, servicesPath(projectID), nil, &services); err != nil {
		return nil, err
	}
	return services, nil
}

// Create creates a CDN service. Initial signing key values are returned only once.
func (s *ServicesService) Create(ctx context.Context, projectID string, req CreateServiceRequest) (*v1alpha1.Service, error) {
	if req.OriginType == "static" && req.StaticOrigin == nil {
		return nil, fmt.Errorf("edgecdnx: staticOrigin is required for a static service")
	}
	if req.OriginType == "s3" && req.S3OriginSpec == nil {
		return nil, fmt.Errorf("edgecdnx: s3OriginSpec is required for an s3 service")
	}
	service := &v1alpha1.Service{}
	if err := s.client.do(ctx, http.MethodPost, servicesPath(projectID), req, service); err != nil {
		return nil, err
	}
	return service, nil
}

// Update patches a CDN service.
func (s *ServicesService) Update(ctx context.Context, projectID, serviceID string, req UpdateServiceRequest) (*v1alpha1.Service, error) {
	service := &v1alpha1.Service{}
	if err := s.client.do(ctx, http.MethodPatch, servicePath(projectID, serviceID), req, service); err != nil {
		return nil, err
	}
	return service, nil
}

// Delete deletes a CDN service.
func (s *ServicesService) Delete(ctx context.Context, projectID, serviceID string) error {
	return s.client.do(ctx, http.MethodDelete, servicePath(projectID, serviceID), nil, nil)
}

// Status returns the service's certificate statuses.
func (s *ServicesService) Status(ctx context.Context, projectID, serviceID string) (*ServiceStatus, error) {
	status := &ServiceStatus{}
	if err := s.client.do(ctx, http.MethodGet, servicePath(projectID, serviceID)+"/status", nil, status); err != nil {
		return nil, err
	}
	return status, nil
}

// Purge requests a service-wide cache purge. Acceptance does not guarantee completion.
// Pass nil to omit the optional request body.
func (s *ServicesService) Purge(ctx context.Context, projectID, serviceID string, req *CachePurgeRequest) (*v1alpha1.Service, error) {
	service := &v1alpha1.Service{}
	var body any
	if req != nil {
		body = req
	}
	if err := s.client.do(ctx, http.MethodPost, servicePath(projectID, serviceID)+"/PURGE", body, service); err != nil {
		return nil, err
	}
	return service, nil
}

// CreateSigningKey creates a key. Its value is returned only in this response.
func (s *ServicesService) CreateSigningKey(ctx context.Context, projectID, serviceID string, req CreateSigningKeyRequest) (*v1alpha1.Service, error) {
	service := &v1alpha1.Service{}
	if err := s.client.do(ctx, http.MethodPost, servicePath(projectID, serviceID)+"/keys", req, service); err != nil {
		return nil, err
	}
	return service, nil
}

// DeleteSigningKey removes a service signing key.
func (s *ServicesService) DeleteSigningKey(ctx context.Context, projectID, serviceID, keyName string) (*v1alpha1.Service, error) {
	service := &v1alpha1.Service{}
	if err := s.client.do(ctx, http.MethodDelete, servicePath(projectID, serviceID)+"/keys/"+pathEscape(keyName), nil, service); err != nil {
		return nil, err
	}
	return service, nil
}

// AddHostAlias adds a host alias to a service.
func (s *ServicesService) AddHostAlias(ctx context.Context, projectID, serviceID string, alias HostAlias) (*v1alpha1.Service, error) {
	service := &v1alpha1.Service{}
	if err := s.client.do(ctx, http.MethodPost, servicePath(projectID, serviceID)+"/host-alias", alias, service); err != nil {
		return nil, err
	}
	return service, nil
}

// DeleteHostAlias removes a service host alias.
func (s *ServicesService) DeleteHostAlias(ctx context.Context, projectID, serviceID, aliasName string) (*v1alpha1.Service, error) {
	service := &v1alpha1.Service{}
	if err := s.client.do(ctx, http.MethodDelete, servicePath(projectID, serviceID)+"/host-alias/"+pathEscape(aliasName), nil, service); err != nil {
		return nil, err
	}
	return service, nil
}
