package logger

// Config 控制日志的输出目标。
type Config struct {
	// 是否向控制台输出日志。
	Console bool `json:"console"`
	// 是否启用远程日志输出。
	Remote bool `json:"remote"`
}
