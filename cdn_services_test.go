package edgecdnx

import (
	"context"
	"encoding/json"
	"net/http"
	"reflect"
	"testing"

	v1alpha1 "github.com/EdgeCDN-X/edgecdnx-controller/api/v1alpha1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestCDNServicesOperations(t *testing.T) {
	ctx := context.Background()
	service := v1alpha1.Service{ObjectMeta: metav1.ObjectMeta{Name: "cdn"}}
	for _, tc := range []struct {
		name     string
		method   string
		path     string
		response any
		call     func(*Client) error
	}{
		{"list", "GET", "/project/proj/services", []v1alpha1.Service{service}, func(c *Client) error {
			got, err := c.Services.List(ctx, "proj")
			if err == nil && (len(got) != 1 || got[0].Name != "cdn") {
				t.Fatalf("services = %+v", got)
			}
			return err
		}},
		{"create", "POST", "/project/proj/services", service, func(c *Client) error {
			got, err := c.Services.Create(ctx, "proj", CreateServiceRequest{
				Name: "cdn", OriginType: "static", Cache: "cache",
				StaticOrigin: &StaticOrigin{Upstream: "origin.example.com", HostHeader: "origin.example.com", Port: 443, Scheme: "Https"},
			})
			if err == nil && got.Name != "cdn" {
				t.Fatalf("service = %+v", got)
			}
			return err
		}},
		{"update", "PATCH", "/project/proj/services/cdn", service, func(c *Client) error {
			_, err := c.Services.Update(ctx, "proj", "cdn", UpdateServiceRequest{WAFEnabled: Ptr(false)})
			return err
		}},
		{"delete", "DELETE", "/project/proj/services/cdn", nil, func(c *Client) error {
			return c.Services.Delete(ctx, "proj", "cdn")
		}},
		{"status", "GET", "/project/proj/services/cdn/status", json.RawMessage(`{"serviceId":"cdn","certificateStatuses":[{"name":"cert","dnsNames":["example.com"],"status":{"revision":2}}]}`), func(c *Client) error {
			got, err := c.Services.Status(ctx, "proj", "cdn")
			if err == nil && (got.ServiceID != "cdn" || len(got.CertificateStatuses) != 1 || string(got.CertificateStatuses[0].Status) != `{"revision":2}`) {
				t.Fatalf("status = %+v", got)
			}
			return err
		}},
		{"purge", "POST", "/project/proj/services/cdn/PURGE", service, func(c *Client) error {
			_, err := c.Services.Purge(ctx, "proj", "cdn", &CachePurgeRequest{Description: "refresh"})
			return err
		}},
		{"create key", "POST", "/project/proj/services/cdn/keys", service, func(c *Client) error {
			_, err := c.Services.CreateSigningKey(ctx, "proj", "cdn", CreateSigningKeyRequest{Name: "key1"})
			return err
		}},
		{"delete key", "DELETE", "/project/proj/services/cdn/keys/key1", service, func(c *Client) error {
			_, err := c.Services.DeleteSigningKey(ctx, "proj", "cdn", "key1")
			return err
		}},
		{"add alias", "POST", "/project/proj/services/cdn/host-alias", service, func(c *Client) error {
			_, err := c.Services.AddHostAlias(ctx, "proj", "cdn", HostAlias{Name: "www.example.com", TargetType: "DELEGATION"})
			return err
		}},
		{"delete alias", "DELETE", "/project/proj/services/cdn/host-alias/www.example.com", service, func(c *Client) error {
			_, err := c.Services.DeleteHostAlias(ctx, "proj", "cdn", "www.example.com")
			return err
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var rec recordedRequest
			status := http.StatusOK
			if tc.name == "delete" {
				status = http.StatusNoContent
			}
			client := newTestClient(t, status, tc.response, &rec)
			if err := tc.call(client); err != nil {
				t.Fatal(err)
			}
			if rec.Method != tc.method || rec.Path != tc.path {
				t.Fatalf("request = %s %s, want %s %s", rec.Method, rec.Path, tc.method, tc.path)
			}
			if tc.name == "purge" && string(rec.Body) != "{\"description\":\"refresh\"}\n" {
				t.Fatalf("purge body = %s", rec.Body)
			}
			if tc.name == "create" {
				var body map[string]any
				if err := json.Unmarshal(rec.Body, &body); err != nil {
					t.Fatal(err)
				}
				origin, ok := body["staticOrigin"].(map[string]any)
				if !ok || !reflect.DeepEqual(body["cacheKey"], map[string]any{}) || origin["scheme"] != "Https" {
					t.Fatalf("create body = %s", rec.Body)
				}
			}
			if tc.name == "add alias" && string(rec.Body) != "{\"name\":\"www.example.com\",\"targetType\":\"DELEGATION\"}\n" {
				t.Fatalf("alias body = %s", rec.Body)
			}
		})
	}
}

func TestServiceCreateRequiresMatchingOrigin(t *testing.T) {
	var rec recordedRequest
	client := newTestClient(t, http.StatusCreated, v1alpha1.Service{}, &rec)
	for _, originType := range []string{"static", "s3"} {
		if _, err := client.Services.Create(context.Background(), "proj", CreateServiceRequest{OriginType: originType}); err == nil {
			t.Fatalf("missing %s origin was accepted", originType)
		}
	}
	if rec.Method != "" {
		t.Fatal("sent invalid request to API")
	}
}

func TestServiceS3OriginPayload(t *testing.T) {
	var rec recordedRequest
	client := newTestClient(t, http.StatusCreated, v1alpha1.Service{}, &rec)
	_, err := client.Services.Create(context.Background(), "proj", CreateServiceRequest{
		Name: "cdn", Cache: "default", OriginType: "s3",
		S3OriginSpec: &S3Origin{AwsSigsVersion: 4, S3AccessKeyID: "id", S3SecretKey: "secret",
			S3BucketName: "bucket", S3Region: "region", S3Server: "storage.example.com",
			S3ServerProto: "Https", S3ServerPort: 443, S3Style: "path"},
	})
	if err != nil {
		t.Fatal(err)
	}
	var body struct {
		S3OriginSpec map[string]any `json:"s3OriginSpec"`
	}
	if err := json.Unmarshal(rec.Body, &body); err != nil {
		t.Fatal(err)
	}
	if body.S3OriginSpec["s3AccessKeyId"] != "id" || body.S3OriginSpec["s3SecretKey"] != "secret" || body.S3OriginSpec["awsSigsVersion"] != float64(4) {
		t.Fatalf("S3 origin = %#v", body.S3OriginSpec)
	}
}

func TestServicePatchPreservesExplicitEmptyAndFalse(t *testing.T) {
	var rec recordedRequest
	client := newTestClient(t, http.StatusOK, v1alpha1.Service{}, &rec)
	emptyHeaders := []string{}
	emptyRewrites := []PathRewrite{}
	_, err := client.Services.Update(context.Background(), "proj", "cdn", UpdateServiceRequest{
		WAFEnabled: Ptr(false),
		CORS:       &ServiceCORS{AllowedHeaders: &emptyHeaders},
		Path:       &ServicePath{Paths: []string{"/"}, Rewrites: &emptyRewrites},
	})
	if err != nil {
		t.Fatal(err)
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body, &body); err != nil {
		t.Fatal(err)
	}
	want := map[string]any{
		"wafEnabled": false,
		"cors":       map[string]any{"allowedHeaders": []any{}},
		"path":       map[string]any{"paths": []any{"/"}, "rewrites": []any{}},
	}
	if !reflect.DeepEqual(body, want) {
		t.Fatalf("body = %#v, want %#v", body, want)
	}
	bodyBytes, err := json.Marshal(ServiceCORS{})
	if err != nil || string(bodyBytes) != "{}" {
		t.Fatalf("omitted CORS fields = %s, %v", bodyBytes, err)
	}
}

func TestServicePurgeOptionalBodyAndError(t *testing.T) {
	var rec recordedRequest
	client := newTestClient(t, http.StatusOK, v1alpha1.Service{}, &rec)
	if _, err := client.Services.Purge(context.Background(), "proj", "cdn", nil); err != nil {
		t.Fatal(err)
	}
	if len(rec.Body) != 0 {
		t.Fatalf("unexpected purge body: %s", rec.Body)
	}
	failed := newTestClient(t, http.StatusConflict, map[string]string{"error": "service changed"}, &rec)
	if _, err := failed.Services.Purge(context.Background(), "proj", "cdn", nil); !IsConflict(err) {
		t.Fatalf("purge error = %v, want conflict", err)
	}
}
