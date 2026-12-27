package invocation

import (
	"context"
	"net"
	"sync/atomic"
	"testing"
	"time"

	"github.com/fireflycore/go-micro/constant"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
	"google.golang.org/protobuf/types/known/emptypb"
)

// 真实 HTTP/2 交互，服务端读完写请求再返回可重试状态。验证客户端独立于代理的投递次数。
func TestUnaryDeliveryBudget(t *testing.T) {
	const method = "/shop.Orders/Create"
	const policy = `{"methodConfig":[{"name":[{"service":"shop.Orders"}],"retryPolicy":{"maxAttempts":3,"initialBackoff":"0.01s","maxBackoff":"0.02s","backoffMultiplier":2,"retryableStatusCodes":["UNAVAILABLE"]}}]}`
	blocked := []string{
		"x-sidecar-subset-version",
		"x-envoy-retry-on",
		"x-envoy-retry-grpc-on",
		"x-envoy-max-retries",
		"x-envoy-retriable-status-codes",
		"x-envoy-retriable-header-names",
		"x-envoy-hedge-on-per-try-timeout",
		"x-envoy-upstream-rq-per-try-timeout-ms",
		"x-envoy-upstream-rq-timeout-ms",
		constant.AuthzSign,
	}
	ctx, cancel := context.WithTimeout(privateContext(t), 2*time.Second)
	defer cancel()
	deadline, _ := ctx.Deadline()
	ctx = metadata.AppendToOutgoingContext(ctx, constant.UserAuthority, "untrusted", constant.ServiceAuthority, "previous")
	for _, k := range blocked {
		ctx = metadata.AppendToOutgoingContext(ctx, k, "override")
	}
	var writes atomic.Int32
	l := bufconn.Listen(1 << 20)
	srv := grpc.NewServer(grpc.UnknownServiceHandler(func(_ any, s grpc.ServerStream) error {
		if err := s.RecvMsg(&emptypb.Empty{}); err != nil {
			return err
		}
		writes.Add(1)
		md, _ := metadata.FromIncomingContext(s.Context())
		for _, k := range blocked {
			if len(md.Get(k)) != 0 {
				t.Errorf("unexpected %s", k)
			}
		}
		for k, v := range map[string]string{
			constant.UserAuthority:    "user-token",
			constant.ServiceAuthority: "current",
			constant.InvokePath:       "/a",
			":authority":              "orders.default.svc.cluster.local:9090",
		} {
			if got := md.Get(k); len(got) != 1 || got[0] != v {
				t.Errorf("incorrect %s", k)
			}
		}
		if d, ok := s.Context().Deadline(); !ok || d.After(deadline.Add(100*time.Millisecond)) {
			t.Error("parent deadline not propagated")
		}
		return status.Error(codes.Unavailable, "unknown write outcome")
	}))
	go srv.Serve(l)
	defer srv.Stop()
	m, err := NewConnectionManager(ConnectionManagerOptions{
		DNSManager: NewDNSManager(&DNSConfig{
			ResolverScheme: "passthrough",
		}),
		DialOptions: []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithDefaultServiceConfig(policy),
			grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return l.DialContext(ctx) })},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()
	u := NewUnaryInvoker(m, 5*time.Second).WithServiceAuthorityProvider(fixedServiceAuthorityProvider("current"))
	err = u.Invoke(ctx, &DNS{Service: "orders"}, method, &emptypb.Empty{}, &emptypb.Empty{})
	if status.Code(err) != codes.Unavailable || writes.Load() != 1 {
		t.Fatalf("writes=%d err=%v", writes.Load(), err)
	}
}

func TestOutgoingCallContextDropsProxyOverrides(t *testing.T) {
	md := metadata.MD{
		"X-Envoy-Retry-On":         {"5xx"},
		"x-envoy-max-retries":      {"5"},
		"x-sidecar-subset-version": {"old"},
		"grpc-timeout":             {"9H"},
		"keep":                     {"yes"},
	}
	out, stop := NewOutgoingCallContext(t.Context(), md, time.Second)
	defer stop()
	got, _ := metadata.FromOutgoingContext(out)
	if len(got) != 1 || len(got.Get("keep")) != 1 || len(md) != 5 {
		t.Fatal("forwarded overrides or modified input")
	}
}
