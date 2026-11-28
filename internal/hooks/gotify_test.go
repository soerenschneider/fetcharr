package hooks

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"text/template"

	"github.com/soerenschneider/fetcharr/internal/config"
	"github.com/soerenschneider/fetcharr/internal/syncer"
)

func Test_buildTemplate(t *testing.T) {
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

func mustBuildTemplate(conf *config.GotifyConfig) *template.Template {
	template, err := BuildGotifyTemplate(conf)
	if err != nil {
		panic(err)
	}
	return template
}

func TestGotifyClient_template(t *testing.T) {
	type fields struct {
		client *http.Client
		token  string
		conf   *config.GotifyConfig
		templ  *template.Template
	}
	type args struct {
		data *HookData
	}
	tests := []struct {
		name    string
		fields  fields
		args    args
		want    string
		wantErr bool
	}{
		{
			name: "",
			fields: fields{
				templ: mustBuildTemplate(&config.GotifyConfig{Stage: config.POST_FAILURE}),
			},
			args: args{
				data: &HookData{},
			},
			want: `## 📊 Fetcharr failure

_Operation failed._`,
			wantErr: false,
		},
		{
			name: "",
			fields: fields{
				templ: mustBuildTemplate(&config.GotifyConfig{Stage: config.POST_SUCCESS_TRANSFER}),
			},
			args: args{
				data: &HookData{
					Stage: "",
					Err:   nil,
					Stats: &syncer.Stats{
						Files:                       []string{"file1.txt", "file2.txt"},
						NumFiles:                    2,
						NumCreatedFiles:             2,
						NumDeletedFiles:             0,
						NumTransferredFiles:         2,
						TotalFileSize:               512,
						TotalBytesSent:              32,
						TotalBytesReceived:          530,
						TotalFileSizeHumanized:      "512 MB",
						TotalBytesSentHumanized:     "",
						TotalBytesReceivedHumanized: "512 MB",
					},
				},
			},
			want: `## 📊 Transfer Summary

**Files processed:** 2
- 🔄 Transferred: 2
- 📦 Total file size: 512 MB

---

### 📁 File Details
The following files were involved:
- file1.txt
- file2.txt

---

_Operation completed successfully._`,
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := &GotifyClient{
				client: tt.fields.client,
				token:  tt.fields.token,
				conf:   tt.fields.conf,
				templ:  tt.fields.templ,
			}
			got, err := w.template(tt.args.data)
			if (err != nil) != tt.wantErr {
				t.Errorf("template() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("template() got = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestNewGotifyClientTokenFile(t *testing.T) {
	conf := &config.GotifyConfig{Name: "gotify", Url: "http://gotify", Stage: config.POST_FAILURE, TokenFile: writeTokenFile(t)}

	client, err := NewGotifyClient(http.DefaultClient, conf)
	if err != nil {
		t.Fatalf("NewGotifyClient() error = %v", err)
	}

	if client.token != "secret" {
		t.Errorf("token = %q, want %q", client.token, "secret")
	}
}

func TestGotifyClientRunSendsTokenAsHeader(t *testing.T) {
	var gotPath, gotQuery, gotKey string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath, gotQuery, gotKey = r.URL.Path, r.URL.RawQuery, r.Header.Get("X-Gotify-Key")
	}))
	defer server.Close()

	conf := &config.GotifyConfig{Name: "gotify", Url: server.URL + "/", Stage: config.POST_FAILURE, Token: "secret"}
	client, err := NewGotifyClient(server.Client(), conf)
	if err != nil {
		t.Fatal(err)
	}

	if err := client.Run(context.Background(), &HookData{Stage: config.POST_FAILURE}); err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	if gotPath != "/message" {
		t.Errorf("path = %q, want %q", gotPath, "/message")
	}
	if gotQuery != "" {
		t.Errorf("query = %q, want no query", gotQuery)
	}
	if gotKey != "secret" {
		t.Errorf("X-Gotify-Key = %q, want %q", gotKey, "secret")
	}
}
