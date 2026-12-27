package service

import "errors"

// Config 定义服务发现使用的逻辑身份和路由参数。
type Config struct {
	// Name 表示业务服务名，例如 auth。
	Name string `json:"name"`
	// Type 表示服务类型片段，默认值通常为 svc。
	Type string `json:"type"`
	// Namespace 表示命名空间，例如 default。
	Namespace string `json:"namespace"`
	// ClusterDomain 表示集群域，默认值通常为 cluster.local。
	ClusterDomain string `json:"cluster_domain"`
	// Port 是服务发现使用的逻辑端口，默认值为 9090。实例监听端口由 server_port 指定。
	Port uint `json:"port"`
	// Weight 表示权重，默认值通常为 100。
	Weight uint `json:"weight"`
}

// Bootstrap 校验服务名并补齐服务发现的默认参数。
func (c *Config) Bootstrap() error {
	if c.Name == "" {
		return errors.New("service.name is empty")
	}
	if c.Type == "" {
		c.Type = "svc"
	}
	if c.Namespace == "" {
		c.Namespace = "default"
	}
	if c.ClusterDomain == "" {
		c.ClusterDomain = "cluster.local"
	}
	if c.Port == 0 {
		c.Port = 9090
	}
	if c.Weight == 0 {
		c.Weight = 100
	}
	return nil
}
