package gm

import (
	"fmt"
	"slices"

	"google.golang.org/grpc"
	health "google.golang.org/grpc/health/grpc_health_v1"
)

// HealthCheckMethods 返回标准 gRPC 健康检查方法，每次返回独立切片，供服务追加自己的免验签方法。
func HealthCheckMethods() []string {
	return []string{
		health.Health_Check_FullMethodName,
		health.Health_List_FullMethodName,
		health.Health_Watch_FullMethodName,
	}
}

// ValidateBusinessMethods 在完成注册后、Serve 前双向比对一元和流式方法。
// 只排除标准健康检查，免验签的业务方法仍须声明在构建能力中。
func ValidateBusinessMethods(services map[string]grpc.ServiceInfo, expected []string) error {
	healthMethods := HealthCheckMethods()
	actual := make(map[string]bool)
	for name, info := range services {
		for _, m := range info.Methods {
			path := "/" + name + "/" + m.Name
			if slices.Contains(healthMethods, path) {
				continue
			}
			actual[path] = true
		}
	}
	for _, path := range expected {
		if !actual[path] {
			return fmt.Errorf("capability method missing or repeated in gRPC service: %q", path)
		}
		delete(actual, path)
	}
	if len(actual) > 0 {
		extra := make([]string, 0, len(actual))
		for path := range actual {
			extra = append(extra, path)
		}
		slices.Sort(extra)
		return fmt.Errorf("gRPC methods missing from capability: %v", extra)
	}
	return nil
}
