package telemetry

import (
	"testing"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/sdk/resource"
)

func TestMergeResourceIncludesEnvironment(t *testing.T) {
	res, err := mergeResource(resource.Default(), &Resource{
		ServiceId:         "app-id",
		Environment:       "prod",
		ServiceName:       "app",
		ServiceVersion:    "v0.1.0",
		ServiceNamespace:  "lhdht",
		ServiceInstanceId: "instance-id",
	})
	if err != nil {
		t.Fatalf("merge resource failed: %v", err)
	}
	if got, want := res.SchemaURL(), resource.Default().SchemaURL(); got != want {
		t.Fatalf("resource schema = %q, want %q", got, want)
	}
	for key, want := range map[string]string{
		"service.name":        "app",
		"service.version":     "v0.1.0",
		"service.id":          "app-id",
		"service.namespace":   "lhdht",
		"service.instance.id": "instance-id",
	} {
		if got, ok := res.Set().Value(attribute.Key(key)); !ok || got.AsString() != want {
			t.Fatalf("resource %s = %q, want %q", key, got.AsString(), want)
		}
	}
	if got, ok := res.Set().Value(attribute.Key("deployment.environment")); !ok || got.AsString() != "prod" {
		t.Fatalf("unexpected deployment.environment: got=%s want=%s", got.AsString(), "prod")
	}
}

func TestMergeResourceInheritsSDKSchema(t *testing.T) {
	// 模拟下游 SDK 使用另一版 Schema，且默认资源已带有服务名。
	base := resource.NewWithAttributes("https://example.org/schemas/test",
		attribute.String("service.name", "default"),
		attribute.String("host.name", "host-a"),
	)
	res, err := mergeResource(base, &Resource{ServiceName: "app"})
	if err != nil {
		t.Fatal(err)
	}
	if got := res.SchemaURL(); got != base.SchemaURL() {
		t.Fatalf("schema = %q, want %q", got, base.SchemaURL())
	}
	for key, want := range map[string]string{
		"service.name": "app",
		"host.name":    "host-a",
	} {
		if got, ok := res.Set().Value(attribute.Key(key)); !ok || got.AsString() != want {
			t.Fatalf("%s = %q, want %q", key, got.AsString(), want)
		}
	}
}
