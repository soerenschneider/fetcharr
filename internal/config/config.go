package config

import (
	"bytes"
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/go-playground/validator/v10"
	"gopkg.in/yaml.v3"
)

var (
	validate *validator.Validate
	once     sync.Once
)

type Config struct {
	SyncerImpl string `yaml:"syncer_impl" validate:"required,oneof=rsync"`
	Rsync      struct {
		// Mandatory options
		Host      string `yaml:"host" validate:"required"`
		LocalDir  string `yaml:"local_dir" validate:"required,endswith=/"`
		RemoteDir string `yaml:"remote_dir" validate:"required,endswith=/"`

		// Advanced options
		BandwidthLimit    string `yaml:"bwlimit" validate:"excludes= "`
		ExcludePattern    string `yaml:"exclude"`
		RemoveSourceFiles bool   `yaml:"remove_source_files"`
		RemoteShell       string `yaml:"remote_shell"`
	} `yaml:"rsync"`

	Timeout       time.Duration `yaml:"timeout" validate:"duration"`
	CooldownTimer time.Duration `yaml:"cooldown_timer" validate:"duration"`

	Hooks []HookConfigContainer `yaml:"hooks"`

	EventSourceImpl []string `yaml:"events_impl" validate:"omitempty,dive,oneof=kafka rabbitmq webhook_server ticker"`
	Kafka           struct {
		// Mandatory options
		Brokers []string `yaml:"brokers" validate:"dive,required"`
		Topic   string   `yaml:"topic"`
		GroupId string   `yaml:"group_id"`

		// Advanced options
		Partition   int    `yaml:"partition" validate:"gte=0,excluded_with=GroupId"`
		TlsCertFile string `yaml:"tls_cert_file" validate:"omitempty,file"`
		TlsKeyFile  string `yaml:"tls_key_file" validate:"omitempty,file"`
		DisableTls  bool   `yaml:"disable_tls" validate:"excluded_with=TlsCertFile TlsKeyFile"`
	} `yaml:"kafka"`

	RabbitMq struct {
		// Mandatory options
		Broker       string `yaml:"broker"`
		Port         int    `yaml:"port" validate:"omitempty,gte=80,lt=65535"`
		QueueName    string `yaml:"queue"`
		ConsumerName string `yaml:"consumer"`
		Vhost        string `yaml:"vhost"`
		Username     string `yaml:"username"`
		Password     string `yaml:"password"`

		// Advanced options
		TlsCertFile string `yaml:"tls_cert_file" validate:"required_with=TlsKeyFile,omitempty,file"`
		TlsKeyFile  string `yaml:"tls_key_file" validate:"required_with=TlsCertFile,omitempty,file"`
	} `yaml:"rabbitmq"`

	Webhook struct {
		// Mandatory options
		Address string `yaml:"address"`

		// Advanced options
		Secret string `yaml:"secret"`
		// BaseUrl is a path prefix the API is served under, e.g. when running behind a reverse proxy.
		BaseUrl string `yaml:"base_url" validate:"omitempty,startswith=/,endsnotwith=/,excludesall=?#{} "`
		// TrustedProxies may set X-Forwarded-For and X-Real-IP.
		TrustedProxies []string `yaml:"trusted_proxies" validate:"dive,ip|cidr"`
		// Deprecated: the endpoint is fixed now, only kept to fail loudly instead of silently ignoring it.
		Path        string `yaml:"path"`
		TlsCertFile string `yaml:"tls_cert_file" validate:"required_unless=TlsKeyFile '',omitempty,filepath"`
		TlsKeyFile  string `yaml:"tls_key_file" validate:"required_unless=TlsCertFile '',omitempty,filepath"`
	} `yaml:"webhook_server"`

	Ticker struct {
		IntervalSeconds int `yaml:"interval_s" validate:"omitempty,gt=300"`
	} `yaml:"ticker"`

	MetricsAddr string `yaml:"metrics_addr" validate:"omitempty,tcp_addr"`

	// HistoryFile is the path of a JSONL file each sync run is appended to.
	HistoryFile string `yaml:"history_file" validate:"omitempty,filepath"`
}

func Validate(s any) error {
	var err error
	once.Do(func() {
		validate = validator.New(validator.WithRequiredStructEnabled())
		err = validate.RegisterValidation("duration", durationValidator)
		validate.RegisterStructValidation(eventSourcesValidator, Config{})
	})
	if err != nil {
		return err
	}
	return validate.Struct(s)
}

// eventSourcesValidator checks that each enabled event source has its mandatory options set.
func eventSourcesValidator(sl validator.StructLevel) {
	conf := sl.Current().Interface().(Config)

	require := func(impl string, field string, value any, empty bool) {
		if empty {
			sl.ReportError(value, field, field, "required_if", "EventSourceImpl "+impl)
		}
	}

	for _, impl := range conf.EventSourceImpl {
		switch impl {
		case "kafka":
			require(impl, "Kafka.Brokers", conf.Kafka.Brokers, len(conf.Kafka.Brokers) == 0)
			require(impl, "Kafka.Topic", conf.Kafka.Topic, conf.Kafka.Topic == "")
		case "rabbitmq":
			require(impl, "RabbitMq.Broker", conf.RabbitMq.Broker, conf.RabbitMq.Broker == "")
			require(impl, "RabbitMq.QueueName", conf.RabbitMq.QueueName, conf.RabbitMq.QueueName == "")
			require(impl, "RabbitMq.Vhost", conf.RabbitMq.Vhost, conf.RabbitMq.Vhost == "")
			// a client certificate replaces username and password
			if conf.RabbitMq.TlsCertFile == "" || conf.RabbitMq.TlsKeyFile == "" {
				require(impl, "RabbitMq.Username", conf.RabbitMq.Username, conf.RabbitMq.Username == "")
				require(impl, "RabbitMq.Password", conf.RabbitMq.Password, conf.RabbitMq.Password == "")
			}
		case "webhook_server":
			require(impl, "Webhook.Address", conf.Webhook.Address, conf.Webhook.Address == "")
		case "ticker":
			require(impl, "Ticker.IntervalSeconds", conf.Ticker.IntervalSeconds, conf.Ticker.IntervalSeconds == 0)
		}
	}
}

func durationValidator(fl validator.FieldLevel) bool {
	field := fl.Field().Interface()

	switch v := field.(type) {
	case string:
		_, err := time.ParseDuration(v)
		return err == nil

	case time.Duration:
		return true // already parsed → valid

	case *time.Duration:
		if v == nil {
			return true // use "required" if needed
		}
		return true

	default:
		return false
	}
}

func Read(file string) (*Config, error) {
	content, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}

	conf := &Config{}
	dec := yaml.NewDecoder(bytes.NewReader(content))
	dec.KnownFields(true) // a misspelt key is an error, not a silent default
	if err := dec.Decode(&conf); err != nil {
		return nil, fmt.Errorf("parse config %s: %w", file, err)
	}
	return conf, err
}
