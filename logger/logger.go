package logger

import (
	"log/slog"
	"os"
	"strings"

	"github.com/spf13/viper"
)

var (
	defaultLogger *slog.Logger
	levelVar      = new(slog.LevelVar)
)

func init() {
	// 设置默认级别为 INFO
	levelVar.Set(slog.LevelInfo)

	// 创建默认 logger
	//defaultLogger = slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
	//	Level: levelVar,
	//}))
	defaultLogger = slog.New(NewSlogFlatHandler(os.Stdout, &slog.HandlerOptions{
		Level: levelVar,
	}))

	// 设置为全局默认 logger
	slog.SetDefault(defaultLogger)
}

// InitLogger 初始化 logger 配置
func InitLogger() {
	// 从 viper 获取日志级别
	logLevel := viper.GetString("log.level")

	// 将字符串转换为 slog.Level
	level := parseLevel(logLevel)

	// 设置日志级别
	levelVar.Set(level)
}

// parseLevel 将字符串转换为 slog.Level
func parseLevel(level string) slog.Level {
	switch strings.ToUpper(level) {
	case "DEBUG":
		return slog.LevelDebug
	case "INFO":
		return slog.LevelInfo
	case "WARN":
		return slog.LevelWarn
	case "ERROR":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

// Debug 是 slog.Debug 的包装器
func Debug(msg string, args ...any) {
	slog.Debug(msg, args...)
}

// Info 是 slog.Info 的包装器
func Info(msg string, args ...any) {
	slog.Info(msg, args...)
}

// Warn 是 slog.Warn 的包装器
func Warn(msg string, args ...any) {
	slog.Warn(msg, args...)
}

// Error 是 slog.Error 的包装器
func Error(msg string, args ...any) {
	slog.Error(msg, args...)
}
