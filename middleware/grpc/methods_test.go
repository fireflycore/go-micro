package gm

import (
	"slices"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	pb "google.golang.org/grpc/health/grpc_health_v1"
)

func TestHealthCheckMethodsAreIndependent(t *testing.T) {
	methods := HealthCheckMethods()
	want := []string{pb.Health_Check_FullMethodName, pb.Health_List_FullMethodName, pb.Health_Watch_FullMethodName}
	if !slices.Equal(methods, want) {
		t.Fatalf("健康检查方法不符 %v", methods)
	}
	methods[0] = "/shop.Orders/Read"
	if !slices.Equal(HealthCheckMethods(), want) {
		t.Fatal("修改服务自己的切片影响了公共健康检查方法")
	}
}

func TestValidateBusinessMethods(t *testing.T) {
	s := grpc.NewServer()
	defer s.Stop()
	pb.RegisterHealthServer(s, health.NewServer())
	info := s.GetServiceInfo()
	if err := ValidateBusinessMethods(info, nil); err != nil {
		t.Fatal(err)
	}
	info["shop.Orders"] = grpc.ServiceInfo{
		Methods: []grpc.MethodInfo{
			{Name: "Read"},
			{
				Name:           "Stream",
				IsServerStream: true,
			},
		},
	}
	want := []string{"/shop.Orders/Stream", "/shop.Orders/Read"}
	if err := ValidateBusinessMethods(info, want); err != nil {
		t.Fatal(err)
	}
	for _, bad := range [][]string{nil, want[:1], {want[0], want[0]}, {want[1], "/shop.Orders/Extra"}} {
		if ValidateBusinessMethods(info, bad) == nil {
			t.Fatalf("accepted %v", bad)
		}
	}
	value := info["grpc.health.v1.Health"]
	value.Methods = append(value.Methods, grpc.MethodInfo{Name: "CheckExtra"})
	info["grpc.health.v1.Health"] = value
	if ValidateBusinessMethods(info, want) == nil {
		t.Fatal("ignored health prefix")
	}
}
