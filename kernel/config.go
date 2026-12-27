package kernel

const (
	// Language 是内核登记时声明的实现语言。
	Language = "Golang"
	// Version 是服务登记上报的内核版本。
	Version = "v1.8.0"
)

// Config 保存当前内核的登记信息。
type Config struct {
	// 内核开发语言
	Language string
	// 内核版本
	Version string
}

// Bootstrap 将内置的语言和版本写入登记配置。
func (c *Config) Bootstrap() {
	c.Language = Language
	c.Version = Version
}
