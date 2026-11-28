package kafka

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/segmentio/kafka-go"
	"github.com/soerenschneider/fetcharr/internal/events"
)

func TestNewReaderPartitionAndGroup(t *testing.T) {
	tests := []struct {
		name    string
		groupId string
		opts    []KafkaReaderOpts
		wantErr bool
	}{
		{name: "group", groupId: "fetcharr"},
		{name: "partition", opts: []KafkaReaderOpts{WithPartition(2)}},
		{name: "partition and group", groupId: "fetcharr", opts: []KafkaReaderOpts{WithPartition(2)}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewReader([]string{"broker:9092"}, "downloads", tt.groupId, tt.opts...)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewReader() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestDialerTls(t *testing.T) {
	tests := []struct {
		name           string
		opts           []KafkaReaderOpts
		wantTls        bool
		wantClientCert bool
	}{
		{name: "tls without client cert", wantTls: true},
		{name: "tls with client cert", opts: []KafkaReaderOpts{WithTlsCert("cert.pem"), WithTlsKey("key.pem")}, wantTls: true, wantClientCert: true},
		{name: "tls disabled", opts: []KafkaReaderOpts{WithoutTls()}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			k, err := NewReader([]string{"broker:9092"}, "downloads", "fetcharr", tt.opts...)
			if err != nil {
				t.Fatal(err)
			}

			dialer := k.dialer()
			if gotTls := dialer.TLS != nil; gotTls != tt.wantTls {
				t.Fatalf("tls = %v, want %v", gotTls, tt.wantTls)
			}
			if !tt.wantTls {
				return
			}
			if gotClientCert := dialer.TLS.GetClientCertificate != nil; gotClientCert != tt.wantClientCert {
				t.Errorf("client cert = %v, want %v", gotClientCert, tt.wantClientCert)
			}
		})
	}
}

// fakeReader returns the given results in order and then blocks until ctx is done.
type fakeReader struct {
	results []error
}

func (f *fakeReader) ReadMessage(ctx context.Context) (kafka.Message, error) {
	if len(f.results) == 0 {
		<-ctx.Done()
		return kafka.Message{}, ctx.Err()
	}
	err := f.results[0]
	f.results = f.results[1:]
	return kafka.Message{}, err
}

func TestConsume(t *testing.T) {
	readErrorBackoff = time.Millisecond

	tests := []struct {
		name       string
		results    []error
		wantEvents int
	}{
		{name: "messages", results: []error{nil, nil}, wantEvents: 2},
		{name: "read errors", results: []error{errors.New("broker unreachable"), nil}, wantEvents: 1},
		{name: "shutdown", results: nil, wantEvents: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			eventChan := make(chan events.EventSyncRequest, 10)

			done := make(chan struct{})
			go func() {
				consume(ctx, &fakeReader{results: tt.results}, eventChan)
				close(done)
			}()

			time.Sleep(50 * time.Millisecond)
			cancel()
			<-done

			if len(eventChan) != tt.wantEvents {
				t.Errorf("events = %d, want %d", len(eventChan), tt.wantEvents)
			}
		})
	}
}
