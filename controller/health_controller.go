package controller

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/itboon/alert-webhook-ding/config"
)

// HealthCheck 健康检查接口
func HealthCheck(c *gin.Context) {
	cfg := config.GlobalConfig

	response := gin.H{
		"status":     "ok",
		"app_name":   cfg.App.Name,
		"version":    cfg.App.Version,
		"env":        cfg.App.Env,
		"debug_mode": cfg.App.Debug,
	}

	slog.Info("Health check requested", "response", response)
	c.JSON(http.StatusOK, response)
}
