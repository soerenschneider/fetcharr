package rabbitmq

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus/testutil"
	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/soerenschneider/fetcharr/internal/events"
	"github.com/soerenschneider/fetcharr/internal/metrics"
)

func TestConsume(t *testing.T) {
	tests := []struct {
		name       string
		setup      func(msgs chan amqp.Delivery, conNotify, chNotify chan *amqp.Error)
		wantErr    bool
		wantEvents int
	}{
		{
			name: "deliveries",
			setup: func(msgs chan amqp.Delivery, _, _ chan *amqp.Error) {
				msgs <- amqp.Delivery{}
				msgs <- amqp.Delivery{}
			},
			wantEvents: 2,
		},
		{
			name: "delivery channel closed",
			setup: func(msgs chan amqp.Delivery, _, _ chan *amqp.Error) {
				close(msgs)
			},
			wantErr: true,
		},
		{
			name: "connection closed gracefully",
			setup: func(_ chan amqp.Delivery, conNotify, _ chan *amqp.Error) {
				close(conNotify)
			},
			wantErr: true,
		},
		{
			name: "channel closed with error",
			setup: func(_ chan amqp.Delivery, _, chNotify chan *amqp.Error) {
				chNotify <- &amqp.Error{Code: 320, Reason: "connection forced"}
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
			defer cancel()

			msgs := make(chan amqp.Delivery, 10)
			conNotify := make(chan *amqp.Error, 1)
			chNotify := make(chan *amqp.Error, 1)
			eventChan := make(chan events.EventSyncRequest, 10)
			tt.setup(msgs, conNotify, chNotify)

			err := consume(ctx, msgs, conNotify, chNotify, eventChan)
			if (err != nil) != tt.wantErr {
				t.Errorf("consume() error = %v, wantErr %v", err, tt.wantErr)
			}
			if len(eventChan) != tt.wantEvents {
				t.Errorf("events = %d, want %d", len(eventChan), tt.wantEvents)
			}
		})
	}
}

func TestRecordError(t *testing.T) {
	counter := metrics.RabbitMqErrors.WithLabelValues("320")
	before := testutil.ToFloat64(counter)

	recordError(fmt.Errorf("listening failed: %w", &amqp.Error{Code: 320, Reason: "connection forced"}))

	if got := testutil.ToFloat64(counter) - before; got != 1 {
		t.Errorf("counter increased by %v, want 1", got)
	}
}

func TestBuildConnectionString(t *testing.T) {
	tests := []struct {
		name string
		conn RabbitMqConnection
		want amqp.URI
	}{
		{
			name: "password auth",
			conn: RabbitMqConnection{BrokerHost: "broker", Port: 5673, Username: "fetcharr", Password: "p@ss/word", Vhost: "prod"},
			want: amqp.URI{Scheme: "amqp", Host: "broker", Port: 5673, Username: "fetcharr", Password: "p@ss/word", Vhost: "prod"},
		},
		{
			name: "default port and vhost",
			conn: RabbitMqConnection{BrokerHost: "broker", Username: "fetcharr", Password: "secret", Vhost: "/"},
			want: amqp.URI{Scheme: "amqp", Host: "broker", Port: 5672, Username: "fetcharr", Password: "secret", Vhost: "/"},
		},
		{
			name: "client cert",
			conn: RabbitMqConnection{BrokerHost: "broker", Vhost: "prod", CertFile: "cert.pem", KeyFile: "key.pem"},
			// amqp fills in its default credentials, they are not used with SASL EXTERNAL
			want: amqp.URI{Scheme: "amqps", Host: "broker", Port: 5671, Username: "guest", Password: "guest", Vhost: "prod"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := &RabbitMqEventListener{connection: tt.conn}

			got, err := amqp.ParseURI(e.buildConnectionString())
			if err != nil {
				t.Fatalf("ParseURI() error = %v", err)
			}
			if got.Scheme != tt.want.Scheme || got.Host != tt.want.Host || got.Port != tt.want.Port ||
				got.Username != tt.want.Username || got.Password != tt.want.Password || got.Vhost != tt.want.Vhost {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}
