package service

import (
	"errors"
	"log/slog"

	"github.com/spf13/viper"
)

type Receiver struct {
	Name         string
	Provider     string
	TemplateName string
	// Template     string
	// TemplateRef  string
	// TemplateFile string
	URL string
}

func GetReceiverConfig(name string) (Receiver, error) {
	var receivers []Receiver
	var receiver Receiver
	err := viper.UnmarshalKey("receivers", &receivers)
	if err != nil {
		slog.Error("Failed to unmarshal receivers")
		return receiver, err
	}
	for _, r := range receivers {
		if r.Name == name {
			return r, nil
		}
	}
	return receiver, errors.New("Receiver not found")
}

func getDingtalkWebhookUrl() string {
	return "https://oapi.dingtalk.com/robot/send?access_token=fef8dcac466cf1d876ab74f29e956db03581cc0e6027ff14201b06e7b6470c3a"
}
