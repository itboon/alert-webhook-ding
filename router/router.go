package router

import (
	"github.com/itboon/alert-webhook-ding/controller"

	"github.com/gin-gonic/gin"
)

// SetupRoutes 设置路由
func SetupRoutes(r *gin.Engine) {
	// 健康检查
	r.GET("/health", controller.HealthCheck)

	// API 路由组
	api := r.Group("/api/v1")
	{
		// 配置相关接口
		api.POST("/send", controller.PostWebhookRequest)
		api.POST("/send/:receiver", controller.SendMessageToReveiver)
	}
}
