# Invocation

`invocation` 包定义 Firefly 当前唯一推荐的出站服务调用模型。

除本文件外，其余说明文档已统一迁移到 `docs/` 目录。

它只负责四件事：

- 用 `DNS` 表达远程业务服务
- 把 DNS 组装成稳定的 gRPC target
- 复用 `grpc.ClientConn`
- 统一构造出站 metadata 与 timeout

它不负责运行时治理能力：

- 实例发现
- 节点选择
- Consul / K8s 后端适配
- endpoint 轮询

## 候选分支的投递约束

- `DNSManager.Build` 在副本上补齐默认值。并发复用同一 DNS 时不会把一个管理器的命名空间写回另一个调用。显式调用 `Normalize` 仍会修改传入值。
- `UnaryInvoker` 用同一个调用期限覆盖凭证准备、连接获取和 RPC。默认 5 秒，父上下文更早到期时沿用更早期限。代理可以有更短的预算。
- 每次重建出站白名单。用户 authority 来自框架私有上下文，服务 authority 取自当前 provider。低层 `NewOutgoingCallContext` 还会清除旧选版、Envoy 控制头和手写 grpc-timeout。
- `ConnectionManager` 即使收到自定义 DialOptions 也会追加 `grpc.WithDisableRetry()`。自定义拨号器须使用传入的 options。自行建立的连接和应用层重试由调用方负责。gRPC 仍可能透明重试确定未交付的请求。写后断连返回结果未知，业务仍需处理幂等。
- 服务启动时可调用 `gm.ValidateBusinessMethods(srv.GetServiceInfo(), expected)` 比对全部已注册方法。只跳过标准健康检查的三个精确路径。实际调用继续按本地应用和 gRPC 捕获的 FullMethod 验签。

## 文档索引

- `docs/ARCHITECTURE.md`：看清组件职责、边界和完整调用时序
- `docs/USAGE.md`：看实际装配方式、repo 接入模式和示例
- `docs/CONTEXT-USAGE.md`：查看旧上下文模型废弃说明
- `docs/TESTING.md`：查看测试范围、覆盖率和测试结论
- `docs/PERFORMANCE.md`：查看基准测试、性能对比和基线
- `docs/TEST_REPORT.md`：历史测试说明归档

## 一句话主线

当前推荐主线只有一条：

1. 启动装配层创建 `DNSManager`
2. 启动装配层创建 `ConnectionManager`
3. 启动装配层创建 `UnaryInvoker`
4. 启动装配层创建 `RemoteServiceManaged`
5. repo 在 `New*Repo(...)` 中通过 `services.Caller("service")` 绑定 `RemoteServiceCaller`
6. repo 方法只保留 `full method + req + resp`

如果 repo 只依赖一个远程业务服务，也可以直接装配 `RemoteServiceCaller`。

## 核心对象

### `DNS`

远程业务服务的标准 DNS 描述。

推荐直接使用字面量，不再额外包一层 builder 或 option helper。

### `DNSManager`

负责默认值补齐、最小校验和最终 `Target` 构造。

### `ConnectionManager`

负责按最终 gRPC target 复用连接。

### `UnaryInvoker`

负责底层真实调用：

- 从运行时和框架私有用户凭证建立当次出站白名单，不复制原始 metadata
- 不发送上一跳 AuthzSign、普通身份、组件 IP 头
- 每一跳覆盖 `X-Firefly-Service-Authority`
- provider 缺失、空 token 或获取失败即拒绝，不降级成用户直调
- 凭证启动链使用独立且绑定单个入口的 `NewBootstrapUnaryInvoker`，不继承入站凭证
- 使用初始化时注入的统一 timeout
- 发起真实 gRPC unary 调用

调用必须显式传入非 nil 的父 context，框架不以 `context.Background()` 替换丢失的请求上下文。
后台任务由调用方明确选择生命周期 context；nil 属于调用错误，沿底层 context 调用自然失败。

### `RemoteServiceCaller`

repo 级远程业务服务调用入口。

适合“当前 repo 已经明确绑定一个远程业务服务”的场景。

### `RemoteServiceManaged`

多业务服务注册表。

适合“当前服务依赖多个远程业务服务”的场景，用来：

- 统一登记多组 `DNS`
- 统一复用一个 `UnaryInvoker`
- 按服务名派生 `RemoteServiceCaller`

## 推荐接入方式

推荐分成两层装配：

- 启动装配层：维护“本服务依赖哪些远程业务服务”
- repo 层：维护“当前 repo 绑定哪个远程业务服务 caller”

建议目录分工：

- provider / bootstrap / `internal/dep`：创建 `RemoteServiceManaged`
- `internal/data/rs_*.go`：在 `New*Repo(...)` 中绑定 `RemoteServiceCaller`
- repo 方法：只保留 `full method + req + resp`

完整示例见 `docs/USAGE.md`。

## 关键约束

- 一个远程业务服务只维护一份 `DNS`
- 同一业务服务下多个 proto 子服务共用同一份 DNS 和连接
- 具体 RPC 由 gRPC `full method` 决定
- `UnaryInvoker` 不再作为 repo 层首选装配入口
- 不再暴露 metadata / timeout 的单次调用覆盖能力

## 快速示例

```go
package example

import (
	"time"

	"github.com/fireflycore/go-micro/authz"
	"github.com/fireflycore/go-micro/invocation"
)

func BuildRemoteServices(manager *invocation.ConnectionManager, provider authz.ServiceAuthorityProvider) *invocation.RemoteServiceManaged {
	invoker := invocation.NewUnaryInvoker(manager, 3*time.Second).
		WithServiceAuthorityProvider(provider)

	return invocation.NewRemoteServiceManaged(
		invoker,
		invocation.DNS{Service: "auth"},
		invocation.DNS{Service: "iam"},
	)
}
```

## 从哪里继续看

- 想看职责边界和完整时序：`docs/ARCHITECTURE.md`
- 想看 repo 怎么接入：`docs/USAGE.md`
- 想确认旧上下文为什么废弃：`docs/CONTEXT-USAGE.md`
- 想看测试现状：`docs/TESTING.md`
- 想看性能基线：`docs/PERFORMANCE.md`
