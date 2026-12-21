# edgecdnx-sdk-go

Go client library (SDK) for the [EdgeCDN-X API](https://github.com/EdgeCDN-X/edgecdnx-api).
It is intended to be reused by any component that needs to talk to the EdgeCDN-X
control plane (CLIs, operators, integrations, UIs, automation).

## Installation

Requires Go 1.26 or later.

```sh
go get github.com/EdgeCDN-X/edgecdnx-sdk-go
```

## Usage

```go
package main

import (
	"context"
	"fmt"
	"log"

	edgecdnx "github.com/EdgeCDN-X/edgecdnx-sdk-go"
)

func main() {
	ctx := context.Background()

	// Authenticate with a project API key (Authorization: ApiKey ak_<id>_<secret>) ...
	client, err := edgecdnx.NewClient("https://api.edgecdnx.com", edgecdnx.WithAPIKey("ak_..."))
	if err != nil {
		log.Fatal(err)
	}

	// ... or with an OIDC bearer token:
	// client, _ := edgecdnx.NewClient(baseURL, edgecdnx.WithBearerToken(token))
	// ... or with a per-request token source (for short-lived tokens):
	// client, _ := edgecdnx.NewClient(baseURL, edgecdnx.WithTokenSource(fetchToken))

	projects, err := client.Projects.List(ctx)
	if err != nil {
		log.Fatal(err)
	}
	for _, p := range projects {
		fmt.Println(p.Name, p.Spec.Description)
	}
}
```

Resource responses reuse the EdgeCDN-X custom resource types from
[`edgecdnx-controller/api/v1alpha1`](https://github.com/EdgeCDN-X/edgecdnx-controller),
so fields match what the API returns. Analytics and service status responses use
SDK types matching their API payloads.

## Resources

| Service                      | Operations                      | Endpoint                                                         |
| ---------------------------- | ------------------------------- | ---------------------------------------------------------------- |
| `client.Projects`            | List, Get, Create               | `/projects`                                                      |
| `client.Zones`               | List, Create, Delete, Analytics | `/project/{project}/zones`                                       |
| `client.DNSRecords`          | List, Get, Create, Update, Delete, Analytics | `/project/{project}/zones/{zone}/dns-endpoints`     |
| `client.APIKeys`             | List, Get, Create, Update, Delete | `/project/{project}/apikeys`                                   |
| `client.Locations`           | List, Get, Create, Update, Delete | `/project/{project}/locations`                                 |
| `client.HealthCheckProfiles` | List, Get, Create, Update, Delete | `/project/{project}/healthcheckprofiles`                       |
| `client.Services`            | List, Create, Update, Delete, Status, Analytics, Purge, signing keys, host aliases | `/project/{project}/services` |

Notes:

- **Projects** — creating a project enrolls it in the free plan automatically on
  the server side; billing (checkout, portal) is out of scope for this SDK. The
  API does not currently expose project update or delete endpoints.
- **Zones** — zone names are unique across the platform; the API exposes list,
  create and delete only.
- **API keys** — the secret token is returned only once by `Create`
  (`CreatedAPIKey.Token`). `UpdateAPIKeyRequest` distinguishes "leave expiry
  unchanged" (default), `SetExpiry(t)` and `ClearExpiry()` (never expires).
  API keys are confined to their project and cannot create projects.
- **DNS records** — `UpdateDNSRecordRequest.ResourceVersion` and
  `DNSRecords.DeleteWithOptions` with `DeleteDNSRecordOptions.ResourceVersion`
  support optimistic concurrency. A stale version returns HTTP 409; refetch
  the record before retrying.
- **Locations** — `CreateLocationRequest.BaseDomain` and
  `UpdateLocationRequest.BaseDomain` configure or clear a location's base
  domain. Node groups support `NodeSelector`, and their nodes support `Cname`.
- **Services** — initial signing key values are returned only on creation;
  newly generated signing key values are returned only by `CreateSigningKey`.
  The API omits certificate private keys and existing signing key values from
  other responses. A successful purge confirms acceptance, not completion.
  `ServiceCORS.AllowedHeaders` and `ServicePath.Rewrites` distinguish an
  omitted value from an explicit empty list.
- **Analytics** — `AnalyticsOptions` accepts optional RFC3339-compatible `From`
  and `To` times; the API supplies defaults and may align returned time bounds.
  Nullable cache ratios and DNS latencies are represented by pointers.

### Examples

```go
// Create a project (free plan).
project, err := client.Projects.Create(ctx, edgecdnx.CreateProjectRequest{
	Name:        "My Project",
	Description: "demo project",
})

// Create a zone.
zone, err := client.Zones.Create(ctx, project.Name, edgecdnx.CreateZoneRequest{
	Email: "admin@example.com",
	Zone:  "example.com",
})

// Create a DNS record (DNS endpoint).
record, err := client.DNSRecords.Create(ctx, project.Name, zone.Name, edgecdnx.CreateDNSRecordRequest{
	DNSName:    "www.example.com",
	RecordType: "A",
	RecordTTL:  edgecdnx.Ptr(300),
	Targets:    []string{"192.0.2.1"},
})

// Create an API key (store key.Token securely — it is shown only once).
key, err := client.APIKeys.Create(ctx, project.Name, edgecdnx.CreateAPIKeyRequest{
	DisplayName: "ci",
	Roles:       []string{"admin"},
})

// Remove an API key expiry.
var update edgecdnx.UpdateAPIKeyRequest
update.ClearExpiry()
_, err = client.APIKeys.Update(ctx, project.Name, key.ID, update)

// Create a CDN service using a static origin.
cdn, err := client.Services.Create(ctx, project.Name, edgecdnx.CreateServiceRequest{
	Name: "Images", OriginType: "static", Cache: "default",
	StaticOrigin: &edgecdnx.StaticOrigin{
		Upstream: "origin.example.com", HostHeader: "origin.example.com",
		Port: 443, Scheme: "Https",
	},
})

// Inspect DNS analytics using the API's default time range.
analytics, err := client.Zones.Analytics(ctx, project.Name, zone.Name, edgecdnx.AnalyticsOptions{})

// Request a service-wide purge; this does not wait for cache nodes to apply it.
service, err := client.Services.Purge(ctx, project.Name, cdn.Name, &edgecdnx.CachePurgeRequest{
	Description: "content updated",
})
```

### Error handling

Non-2xx responses are returned as `*edgecdnx.APIError` with helpers for common
status codes:

```go
_, err := client.Projects.Get(ctx, "missing")
if edgecdnx.IsNotFound(err) {
	// handle 404
}

var apiErr *edgecdnx.APIError
if errors.As(err, &apiErr) {
	fmt.Println(apiErr.StatusCode, apiErr.Message, apiErr.Reason)
}
```

Also available: `IsBadRequest`, `IsUnauthorized`, `IsForbidden`, `IsConflict`.

## Versioning

The SDK uses independent [Semantic Versioning](https://semver.org/), starting at
`v0.1.0`. SDK versions do not track API versions. While the SDK is below `v1.0.0`,
minor releases may introduce breaking changes; patch releases contain compatible
fixes. From `v1.0.0`, breaking SDK changes require a major version bump.

API compatibility is determined by the endpoints and payloads supported by each
release, not by matching version numbers. This initial release implements the
operations listed above; project update/delete and zone get/update are not
available in the current API.

## Development

```sh
go test ./...
go vet ./...
```
