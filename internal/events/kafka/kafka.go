package kafka

import (
	"context"
	"crypto/tls"
	"errors"
	"sync"
	"time"

	"github.com/rs/zerolog/log"
	"github.com/segmentio/kafka-go"
	"github.com/soerenschneider/fetcharr/internal/events"
	"go.uber.org/multierr"
)

const defaultTimeout = 10 * time.Second

// readErrorBackoff is the pause after a failed read, so persistent errors like unreachable brokers don't spin.
var readErrorBackoff = 5 * time.Second

type messageReader interface {
	ReadMessage(ctx context.Context) (kafka.Message, error)
}

type KafkaReader struct {
	brokers   []string
	topic     string
	groupId   string
	partition int

	tlsKey     string
	tlsCert    string
	disableTls bool
}

type KafkaReaderOpts func(*KafkaReader) error

func NewReader(brokers []string, topic string, groupId string, opts ...KafkaReaderOpts) (*KafkaReader, error) {
	if len(brokers) == 0 {
		return nil, errors.New("empty list of kafka brokers supplied")
	}

	if len(topic) == 0 {
		return nil, errors.New("empty topic supplied")
	}

	kafka := &KafkaReader{
		topic:   topic,
		brokers: brokers,
		groupId: groupId,
	}

	var errs error
	for _, opt := range opts {
		err := opt(kafka)
		errs = multierr.Append(errs, err)
	}

	// kafka-go panics if both are set, a consumer group gets its partitions assigned by the broker
	if kafka.partition > 0 && len(kafka.groupId) > 0 {
		errs = multierr.Append(errs, errors.New("partition and groupId are mutually exclusive"))
	}

	return kafka, errs
}

func (k *KafkaReader) Listen(ctx context.Context, eventChan chan events.EventSyncRequest, wg *sync.WaitGroup) error {
	if eventChan == nil {
		return errors.New("closed channel supplied")
	}

	wg.Add(1)

	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers:   k.brokers,
		Topic:     k.topic,
		Partition: k.partition,
		GroupID:   k.groupId,
		MaxBytes:  10e6,
		Dialer:    k.dialer(),
	})

	consume(ctx, r, eventChan)

	err := r.Close()
	wg.Done()
	return err
}

// consume sends a sync request for every message read until ctx is done.
func consume(ctx context.Context, r messageReader, eventChan chan events.EventSyncRequest) {
	for {
		_, err := r.ReadMessage(ctx)
		if ctx.Err() != nil {
			log.Info().Msg("Kafka received signal")
			return
		}

		if err != nil {
			log.Error().Err(err).Msg("Error while reading kafka message")
			select {
			case <-time.After(readErrorBackoff):
			case <-ctx.Done():
			}
			continue
		}

		req := events.EventSyncRequest{
			Source:   "kafka",
			Metadata: "", // TODO
		}

		// don't block shutdown if fetcharr stopped reading events
		select {
		case eventChan <- req:
		case <-ctx.Done():
		}
	}
}

func (k *KafkaReader) dialer() *kafka.Dialer {
	dialer := &kafka.Dialer{
		Timeout:   defaultTimeout,
		DualStack: true,
	}

	if k.disableTls {
		return dialer
	}

	dialer.TLS = &tls.Config{
		MinVersion: tls.VersionTLS12,
	}

	// only offer a client certificate if one is configured, returning an error here would abort the handshake
	if len(k.tlsCert) > 0 && len(k.tlsKey) > 0 {
		dialer.TLS.GetClientCertificate = k.loadTlsClientCerts
	}

	return dialer
}

func (k *KafkaReader) loadTlsClientCerts(info *tls.CertificateRequestInfo) (*tls.Certificate, error) {
	if len(k.tlsCert) == 0 || len(k.tlsKey) == 0 {
		return nil, errors.New("no client certificates defined")
	}

	certificate, err := tls.LoadX509KeyPair(k.tlsCert, k.tlsKey)
	if err != nil {
		log.Error().Err(err).Msg("user-defined client certificates could not be loaded")
	}
	return &certificate, err
}
