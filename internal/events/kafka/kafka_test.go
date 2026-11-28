package kafka

import (
	"testing"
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
