package config

import (
	"testing"
)

func validConfig() *Config {
	conf := &Config{SyncerImpl: "rsync"}
	conf.Rsync.Host = "seedbox"
	conf.Rsync.LocalDir = "/data/"
	conf.Rsync.RemoteDir = "/downloads/"
	conf.Api.Address = ":8080"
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

func TestValidateEventSources(t *testing.T) {
	tests := []struct {
		name    string
		mutate  func(conf *Config)
		wantErr bool
	}{
		{
			name:    "api with address",
			mutate:  func(conf *Config) {},
			wantErr: false,
		},
		{
			name:    "no api",
			mutate:  func(conf *Config) { conf.Api.Address = "" },
			wantErr: false,
		},
		{
			name: "api options without address",
			mutate: func(conf *Config) {
				conf.Api.Address = ""
				conf.Api.Secret = "s3cr3t"
			},
			wantErr: true,
		},
		{
			name:    "api with host and port",
			mutate:  func(conf *Config) { conf.Api.Address = "127.0.0.1:9999" },
			wantErr: false,
		},
		{
			name:    "api address without port",
			mutate:  func(conf *Config) { conf.Api.Address = "localhost" },
			wantErr: true,
		},
		{
			name:    "removed webhook_server section",
			mutate:  func(conf *Config) { conf.RemovedWebhookServer = map[string]any{"address": ":9999"} },
			wantErr: true,
		},
		{
			name:    "removed webhook_server event source",
			mutate:  func(conf *Config) { conf.EventSourceImpl = []string{"webhook_server"} },
			wantErr: true,
		},
		{
			name:    "api with base url",
			mutate:  func(conf *Config) { conf.Api.BaseUrl = "/fetcharr" },
			wantErr: false,
		},
		{
			name:    "api base url without leading slash",
			mutate:  func(conf *Config) { conf.Api.BaseUrl = "fetcharr" },
			wantErr: true,
		},
		{
			name:    "api base url with trailing slash",
			mutate:  func(conf *Config) { conf.Api.BaseUrl = "/fetcharr/" },
			wantErr: true,
		},
		{
			name:    "api base url with mux wildcard",
			mutate:  func(conf *Config) { conf.Api.BaseUrl = "/{x}" },
			wantErr: true,
		},
		{
			name:    "api with trusted proxies",
			mutate:  func(conf *Config) { conf.Api.TrustedProxies = []string{"10.0.0.1", "192.168.0.0/16", "fd00::/8"} },
			wantErr: false,
		},
		{
			name:    "api with invalid trusted proxy",
			mutate:  func(conf *Config) { conf.Api.TrustedProxies = []string{"proxy.local"} },
			wantErr: true,
		},
		{
			name:    "ticker without interval",
			mutate:  func(conf *Config) { conf.EventSourceImpl = []string{"ticker"} },
			wantErr: true,
		},
		{
			name: "kafka without topic",
			mutate: func(conf *Config) {
				conf.EventSourceImpl = []string{"kafka"}
				conf.Kafka.Brokers = []string{"broker:9092"}
				conf.Kafka.GroupId = "fetcharr"
			},
			wantErr: true,
		},
		{
			name: "kafka fully configured",
			mutate: func(conf *Config) {
				conf.EventSourceImpl = []string{"kafka"}
				conf.Kafka.Brokers = []string{"broker:9092"}
				conf.Kafka.Topic = "downloads"
				conf.Kafka.GroupId = "fetcharr"
			},
			wantErr: false,
		},
		{
			name: "kafka with partition instead of group",
			mutate: func(conf *Config) {
				conf.EventSourceImpl = []string{"kafka"}
				conf.Kafka.Brokers = []string{"broker:9092"}
				conf.Kafka.Topic = "downloads"
				conf.Kafka.Partition = 2
			},
			wantErr: false,
		},
		{
			name: "kafka with partition and group",
			mutate: func(conf *Config) {
				conf.EventSourceImpl = []string{"kafka"}
				conf.Kafka.Brokers = []string{"broker:9092"}
				conf.Kafka.Topic = "downloads"
				conf.Kafka.GroupId = "fetcharr"
				conf.Kafka.Partition = 2
			},
			wantErr: true,
		},
		{
			name: "kafka with disabled tls and client cert",
			mutate: func(conf *Config) {
				conf.EventSourceImpl = []string{"kafka"}
				conf.Kafka.Brokers = []string{"broker:9092"}
				conf.Kafka.Topic = "downloads"
				conf.Kafka.GroupId = "fetcharr"
				conf.Kafka.DisableTls = true
				conf.Kafka.TlsCertFile = "/etc/hosts"
			},
			wantErr: true,
		},
		{
			name: "rabbitmq without password",
			mutate: func(conf *Config) {
				conf.EventSourceImpl = []string{"rabbitmq"}
				conf.RabbitMq.Broker = "broker"
				conf.RabbitMq.QueueName = "downloads"
				conf.RabbitMq.Vhost = "/"
				conf.RabbitMq.Username = "fetcharr"
			},
			wantErr: true,
		},
		{
			name: "rabbitmq with client cert instead of password",
			mutate: func(conf *Config) {
				conf.EventSourceImpl = []string{"rabbitmq"}
				conf.RabbitMq.Broker = "broker"
				conf.RabbitMq.QueueName = "downloads"
				conf.RabbitMq.Vhost = "/"
				conf.RabbitMq.TlsCertFile = "/etc/hosts"
				conf.RabbitMq.TlsKeyFile = "/etc/hosts"
			},
			wantErr: false,
		},
		{
			name: "rabbitmq with cert but no key",
			mutate: func(conf *Config) {
				conf.EventSourceImpl = []string{"rabbitmq"}
				conf.RabbitMq.Broker = "broker"
				conf.RabbitMq.QueueName = "downloads"
				conf.RabbitMq.Vhost = "/"
				conf.RabbitMq.Username = "fetcharr"
				conf.RabbitMq.Password = "secret"
				conf.RabbitMq.TlsCertFile = "/etc/hosts"
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			conf := validConfig()
			tt.mutate(conf)
			if err := Validate(conf); (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
