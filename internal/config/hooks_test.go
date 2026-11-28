package config

import (
	"testing"

	"gopkg.in/yaml.v3"
)

func TestHookConfigContainerWebhook(t *testing.T) {
	tests := []struct {
		name    string
		yaml    string
		wantErr bool
	}{
		{
			name:    "without payload",
			yaml:    "{type: webhook, name: hook, endpoint: 'http://host', stage: POST_SUCCESS}",
			wantErr: false,
		},
		{
			name:    "with data",
			yaml:    "{type: webhook, name: hook, endpoint: 'http://host', stage: POST_SUCCESS, data: {key: value}}",
			wantErr: false,
		},
		{
			name:    "with encoded_data_file",
			yaml:    "{type: webhook, name: hook, endpoint: 'http://host', stage: POST_SUCCESS, encoded_data_file: /tmp/payload.tmpl}",
			wantErr: false,
		},
		{
			name:    "with data and encoded_data_file",
			yaml:    "{type: webhook, name: hook, endpoint: 'http://host', stage: POST_SUCCESS, data: {key: value}, encoded_data_file: /tmp/payload.tmpl}",
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var c HookConfigContainer
			if err := yaml.Unmarshal([]byte(tt.yaml), &c); (err != nil) != tt.wantErr {
				t.Errorf("Unmarshal() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
