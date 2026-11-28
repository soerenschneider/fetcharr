package hooks

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/soerenschneider/fetcharr/internal/config"
)

func TestBuildGotifyTemplate(t *testing.T) {
	type args struct {
		conf *config.GotifyConfig
	}
	tests := []struct {
		name    string
		args    args
		wantErr bool
	}{
		{
			name: "build template for post_failure",
			args: args{
				conf: &config.GotifyConfig{
					Stage: config.POST_FAILURE,
				},
			},
			wantErr: false,
		},
		{
			name: "build template for post_failure",
			args: args{
				conf: &config.GotifyConfig{
					Stage: config.POST_SUCCESS_TRANSFER,
				},
			},
			wantErr: false,
		},
		{
			name: "no template available for pre",
			args: args{
				conf: &config.GotifyConfig{
					Stage: config.PRE,
				},
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := BuildGotifyTemplate(tt.args.conf)
			if (err != nil) != tt.wantErr {
				t.Errorf("BuildGotifyTemplate() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
		})
	}
}

func TestBuildGotifyTemplateFromFile(t *testing.T) {
	file := filepath.Join(t.TempDir(), "custom.tmpl")
	if err := os.WriteFile(file, []byte("stage: {{ .Stage }}"), 0o600); err != nil {
		t.Fatal(err)
	}

	templ, err := BuildGotifyTemplate(&config.GotifyConfig{Stage: config.POST_FAILURE, TemplateFile: file})
	if err != nil {
		t.Fatalf("BuildGotifyTemplate() error = %v", err)
	}

	var buf bytes.Buffer
	if err := templ.Execute(&buf, &HookData{Stage: config.POST_FAILURE}); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	if got, want := buf.String(), "stage: POST_FAILURE"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
