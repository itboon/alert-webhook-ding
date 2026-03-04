package config

import (
	"log/slog"

	"github.com/fsnotify/fsnotify"
	"github.com/spf13/viper"
)

// ConfigWatcher 配置文件监听器
type ConfigWatcher struct {
	viper    *viper.Viper
	callback func(*Config)
}

// NewConfigWatcher 创建配置监听器
func NewConfigWatcher(callback func(*Config)) *ConfigWatcher {
	return &ConfigWatcher{
		viper:    viper.New(),
		callback: callback,
	}
}

// StartWatching 开始监听配置文件变化
func (w *ConfigWatcher) StartWatching() error {
	// 设置配置文件
	w.viper.SetConfigName("config")
	w.viper.SetConfigType("yaml")
	w.viper.AddConfigPath(".")

	// 读取配置文件
	if err := w.viper.ReadInConfig(); err != nil {
		return err
	}

	// 监听配置文件变化
	w.viper.WatchConfig()
	w.viper.OnConfigChange(func(e fsnotify.Event) {
		slog.Info("Config file changed", "file", e.Name)
		
		// 重新解析配置
		var newConfig Config
		if err := w.viper.Unmarshal(&newConfig); err != nil {
			slog.Error("Failed to unmarshal new config", "error", err)
			return
		}

		// 配置后处理
		postProcessConfig(&newConfig)

		// 验证新配置
		if err := validateConfig(&newConfig); err != nil {
			slog.Error("New config validation failed", "error", err)
			return
		}

		// 调用回调函数
		if w.callback != nil {
			w.callback(&newConfig)
		}

		// 更新全局配置
		GlobalConfig = &newConfig
		slog.Info("Config reloaded successfully")
	})

	return nil
}
