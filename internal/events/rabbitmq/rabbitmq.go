package rabbitmq

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"sync"

	"github.com/cenkalti/backoff/v5"
	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/rs/zerolog/log"
	"github.com/soerenschneider/fetcharr/internal/events"
	"github.com/soerenschneider/fetcharr/internal/metrics"
	"go.uber.org/multierr"
)

type RabbitMqConnection struct {
	BrokerHost string
	Port       int
	Username   string
	Password   string
	Vhost      string

	// CertFile and KeyFile enable TLS and authenticate with the client certificate (SASL EXTERNAL) instead of username
	// and password.
	CertFile string
	KeyFile  string
}

func (c RabbitMqConnection) usesClientCert() bool {
	return len(c.CertFile) > 0 && len(c.KeyFile) > 0
}

type RabbitMqEventListener struct {
	connection   RabbitMqConnection
	queueName    string
	consumerName string
}

type RabbitMqOpts func(listener *RabbitMqEventListener) error

func New(conn RabbitMqConnection, queueName string, opts ...RabbitMqOpts) (*RabbitMqEventListener, error) {
	ret := &RabbitMqEventListener{
		connection:   conn,
		queueName:    queueName,
		consumerName: "fetcharr",
	}

	var errs error
	for _, opt := range opts {
		if err := opt(ret); err != nil {
			errs = multierr.Append(errs, err)
		}
	}

	return ret, errs
}

func (e *RabbitMqEventListener) buildConnectionString() string {
	u := url.URL{
		Scheme: "amqp",
		Host:   e.connection.BrokerHost,
		Path:   "/" + e.connection.Vhost,
	}

	// without a port, amqp uses the default port of the scheme
	if e.connection.Port > 0 {
		u.Host = net.JoinHostPort(e.connection.BrokerHost, strconv.Itoa(e.connection.Port))
	}

	if e.connection.usesClientCert() {
		u.Scheme = "amqps"
	} else {
		u.User = url.UserPassword(e.connection.Username, e.connection.Password)
	}

	return u.String()
}

func (e *RabbitMqEventListener) dial() (*amqp.Connection, error) {
	if !e.connection.usesClientCert() {
		return amqp.Dial(e.buildConnectionString())
	}

	cert, err := tls.LoadX509KeyPair(e.connection.CertFile, e.connection.KeyFile)
	if err != nil {
		return nil, backoff.Permanent(fmt.Errorf("could not load client certificate: %w", err))
	}

	return amqp.DialTLS_ExternalAuth(e.buildConnectionString(), &tls.Config{
		Certificates: []tls.Certificate{cert},
		MinVersion:   tls.VersionTLS12,
	})
}

func (e *RabbitMqEventListener) Listen(ctx context.Context, eventChan chan events.EventSyncRequest, wg *sync.WaitGroup) error {
	wg.Add(1)
	defer wg.Done()

	operation := func() (any, error) {
		select {
		case <-ctx.Done():
			return nil, nil
		default:
			err := e.listen(ctx, eventChan)
			if err != nil {
				log.Error().Str("component", "rabbitmq").Err(err).Msg("error while listening on rabbitmq events")
				recordError(err)
			}
			return nil, err
		}
	}

	// Retry forever. The default limit of 15 minutes is measured from the first attempt, so it would stop the listener
	// on the first disconnect after 15 minutes of uptime.
	_, err := backoff.Retry[any](ctx, operation,
		backoff.WithBackOff(backoff.NewExponentialBackOff()),
		backoff.WithMaxElapsedTime(0))
	if err != nil && ctx.Err() == nil {
		return fmt.Errorf("could not listen on rabbitmq: %w", err)
	}

	log.Debug().Str("component", "rabbitmq").Msg("Packing up")
	return nil
}

// recordError counts amqp errors by their code. amqp returns them as pointers, so the target must be a **amqp.Error.
func recordError(err error) {
	if amqpErr, ok := errors.AsType[*amqp.Error](err); ok {
		metrics.RabbitMqErrors.WithLabelValues(strconv.Itoa(amqpErr.Code)).Inc()
	}
}

// nolint: cyclop
func (e *RabbitMqEventListener) listen(ctx context.Context, eventChan chan events.EventSyncRequest) error {
	conn, err := e.dial()
	if err != nil {
		return err
	}
	defer func() {
		_ = conn.Close()
	}()
	conNotify := conn.NotifyClose(make(chan *amqp.Error, 1))

	ch, err := conn.Channel()
	if err != nil {
		return err
	}
	defer func() {
		_ = ch.Close()
	}()
	chNotify := ch.NotifyClose(make(chan *amqp.Error, 1))

	msgs, err := ch.Consume(
		e.queueName,
		e.consumerName,
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return backoff.Permanent(err)
	}

	log.Info().Str("component", "rabbitmq").Msg("Listening for messages...")
	return consume(ctx, msgs, conNotify, chNotify, eventChan)
}

// consume sends a sync request for every delivery. It returns an error if the connection, the channel or the delivery
// channel closes, so the caller reconnects.
func consume(ctx context.Context, msgs <-chan amqp.Delivery, conNotify, chNotify <-chan *amqp.Error, eventChan chan events.EventSyncRequest) error {
	for {
		select {
		case err, ok := <-conNotify:
			log.Warn().Err(err).Str("component", "rabbitmq").Msg("connection closed")
			metrics.RabbitMqDisconnects.WithLabelValues("connection").Inc()
			return closeErr("connection", err, ok)
		case err, ok := <-chNotify:
			log.Warn().Err(err).Str("component", "rabbitmq").Msg("channel closed")
			metrics.RabbitMqDisconnects.WithLabelValues("channel").Inc()
			return closeErr("channel", err, ok)
		case _, ok := <-msgs:
			// a closed delivery channel would otherwise yield zero values in a tight loop
			if !ok {
				metrics.RabbitMqDisconnects.WithLabelValues("deliveries").Inc()
				return errors.New("delivery channel closed")
			}

			log.Debug().Str("component", "rabbitmq").Msg("received message")
			req := events.EventSyncRequest{
				Source:   "rabbitmq",
				Metadata: "", // TODO
			}

			// don't block shutdown if fetcharr stopped reading events
			select {
			case eventChan <- req:
			case <-ctx.Done():
				return nil
			}
		case <-ctx.Done():
			log.Debug().Str("component", "rabbitmq").Msg("context done")
			return nil
		}
	}
}

// closeErr avoids returning a typed nil, amqp closes the notify channels without an error on a graceful shutdown.
func closeErr(what string, err *amqp.Error, ok bool) error {
	if !ok || err == nil {
		return fmt.Errorf("%s closed", what)
	}
	return err
}
