package config

import (
	"fmt"

	"gopkg.in/yaml.v3"
)

const (
	WebhookType      = "webhook"
	CmdHookType      = "cmd"
	GotifyHookType   = "gotify"
	JellyfinHookType = "jellyfin"
)

type HookConfig interface {
	GetType() string
	GetName() string
	GetStage() Stage
	ExitOnErr() bool
}

type JellyfinConfig struct {
	Name      string `yaml:"name" validate:"required"`
	Stage     Stage  `yaml:"stage" validate:"required,oneof=PRE POST_SUCCESS POST_SUCCESS_TRANSFER POST_FAILURE"`
	Url       string `yaml:"url" validate:"required,url"`
	Token     string `yaml:"token" validate:"required_without=TokenFile"`
	TokenFile string `yaml:"token_file" validate:"required_without=Token,omitempty,file"`
}

func (w *JellyfinConfig) GetStage() Stage {
	return w.Stage
}

func (w *JellyfinConfig) GetName() string {
	return w.Name
}

func (w *JellyfinConfig) GetType() string {
	return JellyfinHookType
}

func (w *JellyfinConfig) ExitOnErr() bool {
	return false
}

func (w *GotifyConfig) GetStage() Stage {
	return w.Stage
}

func (w *GotifyConfig) GetName() string {
	return w.Name
}

func (w *GotifyConfig) GetType() string {
	return GotifyHookType
}

func (w *GotifyConfig) ExitOnErr() bool {
	return false
}

type GotifyConfig struct {
	Name         string `yaml:"name" validate:"required"`
	Stage        Stage  `yaml:"stage" validate:"required,oneof=PRE POST_SUCCESS POST_SUCCESS_TRANSFER POST_FAILURE"`
	Url          string `yaml:"url" validate:"required,url"`
	Token        string `yaml:"token" validate:"required_without=TokenFile"`
	TokenFile    string `yaml:"token_file" validate:"required_without=Token,omitempty,file"`
	TemplateFile string `yaml:"template_file" validate:"omitempty,file"`
}

type WebhookConfig struct {
	Name            string         `yaml:"name" validate:"required"`
	Stage           Stage          `yaml:"stage" validate:"required,oneof=PRE POST_SUCCESS POST_SUCCESS_TRANSFER POST_FAILURE"`
	Endpoint        string         `yaml:"endpoint" validate:"url"`
	Verb            string         `yaml:"verb" validate:"omitempty,oneof=GET get POST post PATCH patch HEAD head"`
	Data            map[string]any `yaml:"data,omitempty" validate:"excluded_with=EncodedDataFile"`
	EncodedDataFile string         `yaml:"encoded_data_file,omitempty" validate:"omitempty,excluded_with=Data,filepath"`
	ExitOnError     bool           `yaml:"exit_on_error,omitempty"`
}

func (w *WebhookConfig) ExitOnErr() bool {
	return w.ExitOnError
}

func (w *WebhookConfig) GetName() string {
	return w.Name
}

func (w *WebhookConfig) GetStage() Stage {
	return w.Stage
}

func (w *WebhookConfig) GetType() string {
	return WebhookType
}

type CmdHookConfig struct {
	Name        string   `yaml:"name" validate:"required"`
	Stage       Stage    `yaml:"stage" validate:"required,oneof=PRE POST_SUCCESS POST_SUCCESS_TRANSFER POST_FAILURE"`
	Cmds        []string `yaml:"commands" validate:"required"`
	StopOnError *bool    `yaml:"stop_on_error"`
	ExitOnError bool     `yaml:"exit_on_error,omitempty"`
}

func (w *CmdHookConfig) GetStage() Stage {
	return w.Stage
}

func (w *CmdHookConfig) GetName() string {
	return w.Name
}

func (w *CmdHookConfig) GetType() string {
	return CmdHookType
}

func (w *CmdHookConfig) ExitOnErr() bool {
	return w.ExitOnError
}

type HookConfigContainer struct {
	HookConfig HookConfig
}

//nolint:cyclop
func (c *HookConfigContainer) UnmarshalYAML(node *yaml.Node) error {
	type inner struct {
		Type string `yaml:"type"`
	}

	hookType := &inner{}
	if err := node.Decode(hookType); err != nil {
		return err
	}

	switch hookType.Type {
	case WebhookType:
		hook := &WebhookConfig{}
		if err := node.Decode(hook); err != nil {
			return err
		}
		c.HookConfig = hook
	case CmdHookType:
		hook := getDefaultCmdHookConfig()
		if err := node.Decode(hook); err != nil {
			return err
		}
		c.HookConfig = hook
	case GotifyHookType:
		hook := &GotifyConfig{}
		if err := node.Decode(hook); err != nil {
			return err
		}
		c.HookConfig = hook
	case JellyfinHookType:
		hook := &JellyfinConfig{}
		if err := node.Decode(hook); err != nil {
			return err
		}
		c.HookConfig = hook
	default:
		return fmt.Errorf("unknown hook type %q", hookType.Type)
	}

	if err := Validate(c.HookConfig); err != nil {
		return err
	}

	return nil
}

func getDefaultCmdHookConfig() *CmdHookConfig {
	stopOnError := true
	return &CmdHookConfig{
		StopOnError: &stopOnError,
	}
}
