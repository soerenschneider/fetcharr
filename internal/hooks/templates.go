package hooks

import (
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"
	"text/template"

	"github.com/soerenschneider/fetcharr/internal/config"
)

const templatesDir = "templates"

var (
	//go:embed */*.tmpl
	templates embed.FS
)

type TemplateData struct {
	DefaultTemplate []byte
}

func (t *TemplateData) Validate() error {
	if len(t.DefaultTemplate) == 0 {
		return errors.New("no default template defined")
	}
	return nil
}

func GetTemplates() ([]fs.DirEntry, error) {
	return templates.ReadDir(templatesDir)
}

func GetTemplate(file string) ([]byte, error) {
	return templates.ReadFile(file)
}

func BuildGotifyTemplate(conf *config.GotifyConfig) (*template.Template, error) {
	if conf == nil {
		return nil, fmt.Errorf("conf is nil")
	}

	stageNiceName := strings.ReplaceAll(strings.ToLower(string(conf.Stage)), "_", "-")
	templateName := fmt.Sprintf("fetcharr-%s", stageNiceName)
	if conf.TemplateFile != "" {
		return template.New(filepath.Base(conf.TemplateFile)).ParseFiles(conf.TemplateFile)
	}

	templateFile := fmt.Sprintf("templates/gotify-%s.tmpl", stageNiceName)
	templateData, err := GetTemplate(templateFile)
	if err != nil {
		return nil, err
	}

	return template.New(templateName).Parse(string(templateData))
}
