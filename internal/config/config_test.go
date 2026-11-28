package config

import (
	"testing"
)

func validConfig() *Config {
	conf := &Config{SyncerImpl: "rsync"}
	conf.Rsync.Host = "seedbox"
	conf.Rsync.LocalDir = "/data/"
	conf.Rsync.RemoteDir = "/downloads/"
	conf.EventSourceImpl = []string{"webhook_server"}
	conf.Webhook.Address = ":8080"
	return conf
}

func TestValidateTicker(t *testing.T) {
	tests := []struct {
		name     string
		interval int
		wantErr  bool
	}{
		{name: "ticker not configured", interval: 0, wantErr: false},
		{name: "interval too short", interval: 300, wantErr: true},
		{name: "valid interval", interval: 600, wantErr: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			conf := validConfig()
			conf.Ticker.IntervalSeconds = tt.interval
			if err := Validate(conf); (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
