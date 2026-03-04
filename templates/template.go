package templates

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"text/template"

	"github.com/Masterminds/sprig/v3"
	"github.com/spf13/viper"
	"gopkg.in/yaml.v3"
)

//go:embed embed/*.tpl
var templateFiles embed.FS

var templates *template.Template

func init() {
	var err error
	templates, err = parseTemplates()
	if err != nil {
		panic(err)
	}
}

func parseTemplates() (*template.Template, error) {
	// return template.ParseFS(templateFiles, "embed/*.tpl")
	return template.New("embed").Funcs(sprig.FuncMap()).ParseFS(templateFiles, "embed/*.tpl")
}

// GetTemplates returns the parsed templates
func GetTemplates() *template.Template {
	return templates
}

// RenderTemplateToJson
func RenderTemplateToJson(templateName string, sourceMsg []byte) ([]byte, error) {
	var buf bytes.Buffer
	// 解析 JSON 数据
	var data map[string]any
	if err := json.Unmarshal(sourceMsg, &data); err != nil {
		return buf.Bytes(), fmt.Errorf("error unmarshaling JSON: %w", err)
	}
	if strings.HasSuffix(templateName, ".tpl") {
		slog.Warn("Template name do not need an extension.", "templateName", templateName)
	} else {
		templateName = templateName + ".tpl"
	}
	slog.Debug("template: " + templateName)
	// 执行模板
	if templateFileExist(templateName) {
		// t, err := template.ParseFiles(getTemplateFilePath(templateName))
		t, err := template.New(templateName).Funcs(sprig.FuncMap()).ParseFiles(getTemplateFilePath(templateName))
		if err != nil {
			return buf.Bytes(), fmt.Errorf("error parsing template: %w", err)
		}
		if err := t.Execute(&buf, data); err != nil {
			return buf.Bytes(), fmt.Errorf("error executing template: %w", err)
		}
	} else {
		err := templates.ExecuteTemplate(&buf, templateName, data)
		if err != nil {
			return buf.Bytes(), err
		}
	}
	slog.Debug("Rendered template: " + buf.String())
	// return buf.Bytes(), nil
	return yamlToJson(buf.Bytes())
}

func getTemplateFilePath(templateName string) string {
	if !strings.HasSuffix(templateName, ".tpl") {
		templateName = templateName + ".tpl"
	}
	tplHome := viper.GetString("templateHome")
	return filepath.Join(tplHome, templateName)
}

func templateFileExist(templateName string) bool {
	_, err := os.Stat(getTemplateFilePath(templateName))
	if err != nil {
		if os.IsNotExist(err) {
			slog.Debug("template file not exist")
			return false
		}
		slog.Warn("read template file error: ", err.Error())
		return false
	}
	return true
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
