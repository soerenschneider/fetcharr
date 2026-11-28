package hooks

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"text/template"

	"github.com/soerenschneider/fetcharr/internal/config"
)

type GotifyMessage struct {
	Title    string                 `json:"title"`
	Message  string                 `json:"message"`
	Priority int                    `json:"priority"`
	Extras   map[string]interface{} `json:"extras,omitempty"`
}

type GotifyClient struct {
	client *http.Client
	token  string
	conf   *config.GotifyConfig

	templ *template.Template
}

func NewGotifyClient(client *http.Client, conf *config.GotifyConfig) (*GotifyClient, error) {
	if client == nil {
		return nil, fmt.Errorf("client is nil")
	}

	token := conf.Token
	if conf.Token == "" {
		tokenRaw, err := os.ReadFile(conf.TokenFile)
		if err != nil {
			return nil, err
		}
		token = strings.TrimSpace(string(tokenRaw))
	}

	templ, err := BuildGotifyTemplate(conf)
	if err != nil {
		return nil, err
	}

	return &GotifyClient{
		client: client,
		token:  token,
		conf:   conf,
		templ:  templ,
	}, nil
}

func (w *GotifyClient) template(data *HookData) (string, error) {
	if data == nil {
		return "", fmt.Errorf("data is nil")
	}

	buf := &bytes.Buffer{}
	if err := w.templ.Execute(buf, data); err != nil {
		return "", err
	}

	return buf.String(), nil
}

func (w *GotifyClient) Run(ctx context.Context, data *HookData) error {
	message, err := w.template(data)
	if err != nil {
		return err
	}

	payload := GotifyMessage{
		Title:    "📋 Fetcharr Download",
		Message:  message,
		Priority: 5,

		Extras: map[string]interface{}{
			"client::display": map[string]any{
				"contentType": "text/markdown",
			},
		},
	}

	marshalled, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(w.conf.Url, "/")+"/message", bytes.NewBuffer(marshalled))
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/json")
	// pass the token as header, a query parameter would end up in request logs
	req.Header.Set("X-Gotify-Key", w.token)

	resp, err := w.client.Do(req)
	if err != nil {
		return err
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode >= 300 {
		return fmt.Errorf("gotify returned status %s", resp.Status)
	}

	return nil
}

func (w *GotifyClient) GetType() string {
	return w.conf.GetType()
}

func (w *GotifyClient) GetName() string {
	return w.conf.GetName()
}

func (w *GotifyClient) GetStage() config.Stage {
	return w.conf.GetStage()
}

func (w *GotifyClient) ExitOnErr() bool {
	return w.conf.ExitOnErr()
}
