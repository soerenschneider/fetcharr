package hooks

import (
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
