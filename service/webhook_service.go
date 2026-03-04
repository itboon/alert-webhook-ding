package service

import (
	"bytes"
	"io"
	"log/slog"
	"net/http"

	"github.com/itboon/alert-webhook-ding/templates"
)

type WebhookRequest struct {
	URL string
	// TemplateRef string
	// TemplateStr string
	SourceMsg []byte
	// Template
	TemplateName string
}

func NewWebhookRequest(url, templateName string, sourceMsg []byte) WebhookRequest {
	return WebhookRequest{
		URL:       url,
		SourceMsg: sourceMsg,
		// Template:     NewTemplateFromConfig(templateName),
		TemplateName: templateName,
	}
}

func (wr WebhookRequest) Post() error {
	data, err := wr.templateOutput()
	if err != nil {
		slog.Error(err.Error())
		return err
	}
	return httpPostJson(wr.URL, data)
}

func PostWebhookRequest(url, templateName string, sourceMsg []byte) error {
	wr := NewWebhookRequest(url, templateName, sourceMsg)
	// log.Printf("[debug] templateName %s\n", templateName)
	// log.Printf("[debug] Template.name %s, Template.text: %s\n", wr.Template.Name, wr.Template.Text)
	return wr.Post()
}

func PostWebhookForReceiver(receiver string, sourceMsg []byte) error {
	rec, err := GetReceiverConfig(receiver)
	if err != nil {
		return err
	}
	wr := NewWebhookRequest(rec.URL, rec.TemplateName, sourceMsg)
	// log.Printf("[debug] templateName %s\n", templateName)
	// log.Printf("[debug] Template.name %s, Template.text: %s\n", wr.Template.Name, wr.Template.Text)
	return wr.Post()
}

func (wr WebhookRequest) templateOutput() ([]byte, error) {
	// log.Printf("[debug] Template.name %s, Template.text: %s\n", wr.Template.Name, wr.Template.Text)
	// return templateOutput(wr.Text, wr.SourceMsg)
	return templates.RenderTemplateToJson(wr.TemplateName, wr.SourceMsg)
}

func SendMessage(rawMsg []byte, rec Receiver) error {
	// tmpl := getTemplateFromConfig(rec.TemplateRef)
	// data, err := renderTemplateToJson(rec.TemplateName, rawMsg)
	data, err := templates.RenderTemplateToJson(rec.TemplateName, rawMsg)
	if err != nil {
		slog.Error(err.Error())
		return err
	}
	return httpPostJson(rec.URL, data)
}

func SendMessageDefault(rawMsg []byte) error {
	// tmpl := getTemplateFromConfig("dingtalkYaml")
	data, err := templates.RenderTemplateToJson("dingtalk", rawMsg)
	if err != nil {
		slog.Error(err.Error())
	}
	url := getDingtalkWebhookUrl()
	return httpPostJson(url, data)
}

func httpPostJson(url string, body []byte) error {
	slog.Debug("service.httpPostJson", "url", url, "body", string(body))
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(body))
	if err != nil {
		slog.Error(err.Error())
		return err
	}
	defer resp.Body.Close()
	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		slog.Error(err.Error())
		return err
	}
	slog.Info("service.httpPostJson", "status", resp.Status, "body", string(bodyBytes))
	return nil
}
