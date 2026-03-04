package controller

import (
	"log/slog"

	"github.com/itboon/alert-webhook-ding/service"

	"github.com/gin-gonic/gin"
)

func PostWebhookRequest(c *gin.Context) {
	sourceMsg, err := c.GetRawData()
	if err != nil {
		slog.Error("gin GetRawData error", "error", err)
		c.AbortWithError(500, err)
	}
	url := c.Query("url")
	tname := c.Query("t")
	if tname == "" {
		tname = service.GetDefaultTemplateName()
	}
	// log.Printf("[debug] [controller.PostWebhookRequest] url: %s, templateName: %s\n", url, tname)
	slog.Info("[controller.PostWebhookRequest] " + "url: " + url + "templateName: " + tname)
	slog.Debug("[controller.PostWebhookRequest]", "request", string(sourceMsg))
	slog.Debug(string(sourceMsg))
	err = service.PostWebhookRequest(url, tname, sourceMsg)
	if err != nil {
		slog.Error(err.Error())
		c.AbortWithError(500, err)
	}
	c.JSON(200, "webhook ok")
}

func PostWebhookForReceiver(c *gin.Context) {
	sourceMsg, err := c.GetRawData()
	if err != nil {
		slog.Error("gin GetRawData error", "error", err)
		c.AbortWithError(500, err)
	}
	receiver := c.Param("receiver")
	slog.Debug("controller.PostWebhookRequest", "receiver", receiver)
	slog.Debug("controller.PostWebhookRequest", "request", string(sourceMsg))
	err = service.PostWebhookForReceiver(receiver, sourceMsg)
	if err != nil {
		slog.Error(err.Error())
		c.AbortWithError(500, err)
	}
	c.JSON(200, "webhook ok")
}

func SendMessage(c *gin.Context) {
	raw, err := c.GetRawData()
	if err != nil {
		slog.Error("gin GetRawData error", "error", err)
	}
	err = service.SendMessageDefault(raw)
	if err != nil {
		slog.Error(err.Error())
		c.AbortWithError(500, err)
	}
	c.JSON(200, "webhook ok")
}

func SendMessageToReveiver(c *gin.Context) {
	rec := c.Param("receiver")
	slog.Info("receiver name :" + rec)
	r, err := service.GetReceiverConfig(rec)
	if err != nil {
		slog.Error("GetReceiverConfig error", "error", err)
	}
	raw, err := c.GetRawData()
	if err != nil {
		slog.Error("gin GetRawData error", "error", err)
	}
	err = service.SendMessage(raw, r)
	if err != nil {
		slog.Error(err.Error())
		c.AbortWithError(500, err)
	}
	c.JSON(200, "webhook ok")
}

func SendMessageTest(c *gin.Context) {
	raw := getPrometheusExampleJson()
	err := service.SendMessageDefault([]byte(raw))
	if err != nil {
		slog.Error(err.Error())
		c.AbortWithError(500, err)
	}
	c.JSON(200, "webhook ok")
}
