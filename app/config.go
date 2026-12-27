package app

import (
	"errors"

	"github.com/google/uuid"
)

// Config 描述应用身份和部署环境。
type Config struct {
	// 应用标识。
	Id string `json:"id"`
	// 应用环境
	Env string `json:"env"`
	// 应用名称
	Name string `json:"name"`
	// 应用密钥
	Secret string `json:"secret"`
	// 应用版本
	Version string `json:"version"`
	// 本次启动生成的实例标识。
	InstanceId string `json:"instance_id"`
}

// Bootstrap 校验应用配置并为本次启动分配实例标识。
func (c *Config) Bootstrap() error {
	if c.Id == "" {
		return errors.New("app.id is empty")
	}
	if c.Env == "" {
		return errors.New("app.env is empty")
	}
	if c.Name == "" {
		return errors.New("app.name is empty")
	}
	if c.Secret == "" {
		return errors.New("app.secret is empty")
	}
	if c.Version == "" {
		return errors.New("app.version is empty")
	}
	c.InstanceId = uuid.Must(uuid.NewV7()).String()
	return nil
}
