package telemetry

import (
	"context"
	"errors"
	"net/http"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/propagation"
	sdklog "go.opentelemetry.io/otel/sdk/log"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.43.0"
)

// Providers 统一管理已启用的 OpenTelemetry 组件。
type Providers struct {
	// 负责采集和导出调用链数据。
	TracerProvider *sdktrace.TracerProvider
	// 负责采集服务指标。
	MeterProvider *sdkmetric.MeterProvider
	// 负责导出结构化日志。
	LoggerProvider *sdklog.LoggerProvider

	// MetricsHandler 供 Prometheus 通过 /metrics 拉取指标。
	MetricsHandler http.Handler
}

// DefaultInitTimeout 是初始化 Telemetry 的默认超时时间。
const DefaultInitTimeout = 3 * time.Second

// NewProviders 创建并初始化 Telemetry Providers。
// 初始化过程使用 DefaultInitTimeout 作为默认超时控制。
func NewProviders(config *Config, source *Resource) (*Providers, error) {
	ctx, cancel := context.WithTimeout(context.Background(), DefaultInitTimeout)
	defer cancel()

	p := &Providers{}

	// 1. 创建 Resource
	res, err := mergeResource(resource.Default(), source)
	if err != nil {
		return nil, err
	}

	// 2. 设置全局 Propagator
	// 使用 W3C Trace Context 和 Baggage 标准
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{},
		propagation.Baggage{},
	))

	otlpEndpoint := config.OTLPEndpoint
	insecure := config.Insecure

	// 3. 初始化 Traces
	if config.Traces {
		tp, err := NewTracerProvider(ctx, res, otlpEndpoint, insecure)
		if err != nil {
			return nil, err
		}
		p.TracerProvider = tp
		// 设置全局 TracerProvider
		otel.SetTracerProvider(tp)
	}

	// 4. 初始化 Metrics
	if config.Metrics {
		mp, mh, err := NewMeterProvider(res)
		if err != nil {
			return nil, err
		}
		p.MeterProvider = mp
		p.MetricsHandler = mh
		// 设置全局 MeterProvider
		otel.SetMeterProvider(mp)
	}

	// 5. 初始化 Logs
	if config.Logs {
		lp, err := NewLoggerProvider(ctx, res, otlpEndpoint, insecure)
		if err != nil {
			return nil, err
		}
		p.LoggerProvider = lp
		// 设置全局 LoggerProvider
		otel.SetLoggerProvider(lp)
	}

	return p, nil
}

// mergeResource 将服务身份合入基础资源，供链路、指标和日志共用。
func mergeResource(base *resource.Resource, source *Resource) (*resource.Resource, error) {
	attrs := []attribute.KeyValue{
		semconv.ServiceName(source.ServiceName),
		semconv.ServiceVersion(source.ServiceVersion),
		semconv.ServiceNamespace(source.ServiceNamespace),
		semconv.ServiceInstanceID(source.ServiceInstanceId),
		attribute.String("service.id", source.ServiceId),
	}
	if source.Environment != "" {
		attrs = append(attrs, attribute.String("deployment.environment", source.Environment))
	}
	// 服务属性沿用 SDK 默认资源的 Schema。下游独立升级 SDK 时，固定的
	// semconv.SchemaURL 可能与默认资源冲突，导致所有信号初始化失败。
	return resource.Merge(base, resource.NewSchemaless(attrs...))
}

// Shutdown 在同一超时期限内依次关闭日志、指标和链路组件，并汇总错误。
func (p *Providers) Shutdown() error {
	ctx, cancel := context.WithTimeout(context.Background(), DefaultInitTimeout)
	defer cancel()

	var out error

	if p.LoggerProvider != nil {
		if err := p.LoggerProvider.Shutdown(ctx); err != nil {
			out = errors.Join(out, err)
		}
	}
	if p.MeterProvider != nil {
		if err := p.MeterProvider.Shutdown(ctx); err != nil {
			out = errors.Join(out, err)
		}
	}
	if p.TracerProvider != nil {
		if err := p.TracerProvider.Shutdown(ctx); err != nil {
			out = errors.Join(out, err)
		}
	}

	return out
}
