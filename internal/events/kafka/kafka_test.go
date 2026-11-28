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
