package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"path/filepath"
	"strings"
	"text/template"

	"github.com/spf13/viper"
	"gopkg.in/yaml.v3"
)

// type Template struct {
// 	Name string
// 	Text string
// }

// func NewTemplateFromConfig(name string) Template {
// 	return Template{
// 		Name: name,
// 		Text: getTemplateFromConfig(name),
// 	}
// }

func renderTemplateFromFile(templateName string, sourceMsg []byte) (bytes.Buffer, error) {
	var buf bytes.Buffer
	// 解析模板
	tplHome := viper.GetString("templateHome")
	file := filepath.Join(tplHome, templateName+".tpl")
	if strings.HasSuffix(templateName, ".tpl") {
		slog.Warn("Template name do not need an extension", "templateName", templateName)
	}
	t, err := template.ParseFiles(file)
	if err != nil {
		return buf, fmt.Errorf("error parsing template: %w", err)
	}
	// 解析 JSON 数据
	var data map[string]any
	if err := json.Unmarshal(sourceMsg, &data); err != nil {
		return buf, fmt.Errorf("error unmarshaling JSON: %w", err)
	}
	// 执行模板
	if err := t.Execute(&buf, data); err != nil {
		return buf, fmt.Errorf("error executing template: %w", err)
	}
	slog.Debug("Rendered template: " + buf.String())
	return buf, nil
}

func renderTemplateToJson(templateName string, sourceMsg []byte) ([]byte, error) {
	buf, err := renderTemplateFromFile(templateName, sourceMsg)
	if err != nil {
		return nil, err
	}
	return yamlToJson(buf.Bytes())
}

func yamlToJson(yamlData []byte) ([]byte, error) {
	var data any
	err := yaml.Unmarshal(yamlData, &data)
	if err != nil {
		return nil, fmt.Errorf("error parsing YAML: %w", err)
	}
	// 将 interface{} 转换为 JSON
	jsonData, err := json.Marshal(data)
	if err != nil {
		return nil, fmt.Errorf("error converting to JSON: %v", err)
	}
	// 打印 JSON 结果
	fmt.Println(string(jsonData))
	return jsonData, nil
}

func GetDefaultTemplateName() string {
	return viper.GetString("DefaultTemplateName")
}
