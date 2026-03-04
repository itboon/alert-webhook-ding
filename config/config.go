package config

import (
	"fmt"
	"log/slog"
	"os"
	"strings"
	"time"

	"github.com/spf13/viper"
)

// Config 主配置结构体
type Config struct {
	App      AppConfig      `mapstructure:"app"`
	Server   ServerConfig   `mapstructure:"server"`
	Log      LogConfig      `mapstructure:"log"`
	Features FeaturesConfig `mapstructure:"features"`
}

type AppConfig struct {
	Name    string `mapstructure:"name"`
	Version string `mapstructure:"version"`
	Debug   bool   `mapstructure:"debug"`
	Env     string `mapstructure:"env"`
}

type ServerConfig struct {
	Host           string        `mapstructure:"host"`
	Port           int           `mapstructure:"port"`
	ReadTimeout    time.Duration `mapstructure:"read_timeout"`
	WriteTimeout   time.Duration `mapstructure:"write_timeout"`
	MaxHeaderBytes int           `mapstructure:"max_header_bytes"`
}

type LogConfig struct {
	Level      string `mapstructure:"level"`
	Format     string `mapstructure:"format"`
	Output     string `mapstructure:"output"`
	FilePath   string `mapstructure:"file_path"`
	MaxSize    int    `mapstructure:"max_size"`
	MaxBackups int    `mapstructure:"max_backups"`
	MaxAge     int    `mapstructure:"max_age"`
}

type FeaturesConfig struct {
	EnableSwagger bool `mapstructure:"enable_swagger"`
	EnableMetrics bool `mapstructure:"enable_metrics"`
	EnableCORS    bool `mapstructure:"enable_cors"`
}

type APIConfig struct {
	URL     string        `mapstructure:"url"`
	Key     string        `mapstructure:"key"`
	Timeout time.Duration `mapstructure:"timeout"`
}

var GlobalConfig *Config

// Load 加载配置的主函数，演示多种配置源
func Load() (*Config, error) {
	v := viper.New()

	// 1. 设置配置文件相关
	v.SetConfigName("config")
	v.SetConfigType("yaml")
	v.AddConfigPath(".")
	v.AddConfigPath("./config")
	v.AddConfigPath("/etc/app/")

	// 2. 设置环境变量
	v.AutomaticEnv()
	v.SetEnvPrefix("AWD") // 环境变量前缀
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	// 3. 设置默认值
	setDefaults(v)

	// 4. 读取主配置文件
	if err := v.ReadInConfig(); err != nil {
		slog.Warn("Failed to read main config file", "error", err)
	} else {
		slog.Info("Using config file", "file", v.ConfigFileUsed())
	}

	// 5. 根据环境加载特定配置文件
	env := v.GetString("app.env")
	if env != "" {
		envConfigName := fmt.Sprintf("config.%s", env)
		v.SetConfigName(envConfigName)

		if err := v.MergeInConfig(); err != nil {
			slog.Info("No env specific config found", "env", env)
		} else {
			slog.Info("Merged env config", "env", env)
		}
	}

	// 6. 从环境变量文件加载（如果存在）
	loadEnvFile(v)

	// 7. 解析配置到结构体
	var config Config
	if err := v.Unmarshal(&config); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	// 8. 配置后处理
	postProcessConfig(&config)

	// 9. 验证配置
	if err := validateConfig(&config); err != nil {
		return nil, fmt.Errorf("config validation failed: %w", err)
	}

	GlobalConfig = &config
	return &config, nil
}

// setDefaults 设置默认值
func setDefaults(v *viper.Viper) {
	// 应用默认值
	v.SetDefault("app.name", "default-app")
	v.SetDefault("app.version", "1.0.0")
	v.SetDefault("app.debug", false)
	v.SetDefault("app.env", "dev")

	// 服务器默认值
	v.SetDefault("server.host", "0.0.0.0")
	v.SetDefault("server.port", 8099)
	v.SetDefault("server.read_timeout", 30)
	v.SetDefault("server.write_timeout", 30)

	// 日志默认值
	v.SetDefault("log.level", "info")
	v.SetDefault("log.format", "text")
	v.SetDefault("log.output", "stdout")

	// 功能开关默认值
	v.SetDefault("features.enable_swagger", true)
	v.SetDefault("features.enable_metrics", false)
	v.SetDefault("features.enable_cors", true)
}

// loadEnvFile 加载环境变量文件
func loadEnvFile(v *viper.Viper) {
	envFiles := []string{".env", ".env.local"}

	for _, envFile := range envFiles {
		if _, err := os.Stat(envFile); err == nil {
			v.SetConfigFile(envFile)
			v.SetConfigType("env")
			if err := v.MergeInConfig(); err != nil {
				slog.Warn("Failed to load env file", "file", envFile, "error", err)
			} else {
				slog.Info("Loaded env file", "file", envFile)
			}
		}
	}
}

// postProcessConfig 配置后处理
func postProcessConfig(config *Config) {
	// 转换时间单位
	config.Server.ReadTimeout *= time.Second
	config.Server.WriteTimeout *= time.Second
}

// validateConfig 验证配置
func validateConfig(config *Config) error {
	if config.App.Name == "" {
		return fmt.Errorf("app name is required")
	}
	if config.Server.Port <= 0 || config.Server.Port > 65535 {
		return fmt.Errorf("invalid server port: %d", config.Server.Port)
	}
	return nil
}

// GetServerAddr 获取服务器地址
func (c *Config) GetServerAddr() string {
	return fmt.Sprintf("%s:%d", c.Server.Host, c.Server.Port)
}

// IsProduction 判断是否为生产环境
func (c *Config) IsProduction() bool {
	return c.App.Env == "prod"
}

// IsDevelopment 判断是否为开发环境
func (c *Config) IsDevelopment() bool {
	return c.App.Env == "dev"
}
