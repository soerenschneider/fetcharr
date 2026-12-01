package webhook_server

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/netip"
	"sync"
	"sync/atomic"
	"time"

	"github.com/rs/zerolog/log"
	"github.com/soerenschneider/fetcharr/api"
	"github.com/soerenschneider/fetcharr/internal/events"
	"github.com/soerenschneider/fetcharr/internal/history"
	"github.com/soerenschneider/fetcharr/pkg/client"
	"github.com/soerenschneider/fetcharr/pkg/models"
	"go.uber.org/multierr"
)

const (
	healthzPath = "/healthz"

	defaultHistoryLimit = 50
	maxHistoryLimit     = 1000
)

type WebhookServer struct {
	address   string
	eventChan chan events.EventSyncRequest

	shutdownOngoing atomic.Bool

	// optional
	certFile string
	keyFile  string
	// secretHash is the sha256 of the shared secret, nil if no secret is configured.
	secretHash []byte
	history    history.Reader
	// baseUrl is an optional path prefix, the API is served under baseUrl + the server url from the spec.
	baseUrl string
	// trustedProxies may set X-Forwarded-For and X-Real-IP, the headers of everybody else are ignored.
	trustedProxies []netip.Prefix
}

// the server implements the operations defined in api/openapi.yaml
var _ StrictServerInterface = (*WebhookServer)(nil)

type WebhookServerOpts func(*WebhookServer) error

func New(address string, opts ...WebhookServerOpts) (*WebhookServer, error) {
	if len(address) == 0 {
		return nil, errors.New("empty address provided")
	}

	w := &WebhookServer{
		address: address,
	}

	var errs error
	for _, opt := range opts {
		if err := opt(w); err != nil {
			errs = multierr.Append(errs, err)
		}
	}

	return w, errs
}

func (w *WebhookServer) IsTLSConfigured() bool {
	return len(w.certFile) > 0 && len(w.keyFile) > 0
}

func (s *WebhookServer) handler() (http.Handler, error) {
	specBasePath, err := api.BasePath()
	if err != nil {
		return nil, err
	}
	basePath := s.baseUrl + specBasePath

	strict := NewStrictHandlerWithOptions(s, nil, StrictHTTPServerOptions{
		RequestErrorHandlerFunc:  badRequest,
		ResponseErrorHandlerFunc: internalError,
	})
	mux := HandlerWithOptions(strict, StdHTTPServerOptions{
		BaseURL:          basePath,
		ErrorHandlerFunc: badRequest,
	})

	auth, err := s.requireSecret(mux, basePath)
	if err != nil {
		return nil, err
	}

	// healthz is for probes, not for API clients: it is not part of the spec, does not check the secret and ignores
	// the base url, as probes talk to fetcharr directly.
	root := http.NewServeMux()
	root.HandleFunc(healthzPath, s.handleHealthz)
	root.Handle("/", s.withRemoteAddr(auth))
	return root, nil
}

func (s *WebhookServer) handleHealthz(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	if s.shutdownOngoing.Load() {
		// stop load balancers from sending new requests
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write([]byte("shutting down\n"))
		return
	}
	_, _ = w.Write([]byte("ok\n"))
}

func (s *WebhookServer) RequestSync(ctx context.Context, _ RequestSyncRequestObject) (RequestSyncResponseObject, error) {
	if s.shutdownOngoing.Load() {
		return RequestSync503JSONResponse{UnavailableJSONResponse{Message: "server is shutting down"}}, nil
	}

	syncRequest := events.EventSyncRequest{
		Source:   "webhook",
		Metadata: remoteAddr(ctx),
	}

	// A successful send means the request was accepted, there is no reply to wait for.
	select {
	case s.eventChan <- syncRequest:
		return RequestSync202Response{}, nil
	case <-time.After(500 * time.Millisecond):
		return RequestSync503JSONResponse{UnavailableJSONResponse{Message: "server busy, try again later"}}, nil
	case <-ctx.Done():
		// client went away
		return nil, ctx.Err()
	}
}

func (s *WebhookServer) GetHistory(_ context.Context, request GetHistoryRequestObject) (GetHistoryResponseObject, error) {
	if s.history == nil {
		return GetHistory404JSONResponse{Message: "sync history is not enabled"}, nil
	}

	limit := defaultHistoryLimit
	if request.Params.Limit != nil {
		limit = *request.Params.Limit
	}
	if limit < 1 || limit > maxHistoryLimit {
		return GetHistory400JSONResponse{BadRequestJSONResponse{Message: fmt.Sprintf("limit must be between 1 and %d", maxHistoryLimit)}}, nil
	}

	entries, err := s.history.Latest(limit)
	if err != nil {
		log.Error().Err(err).Msg("could not read sync history")
		return GetHistory500JSONResponse{InternalErrorJSONResponse{Message: "could not read sync history"}}, nil
	}

	return GetHistory200JSONResponse{Entries: entries}, nil
}

func (s *WebhookServer) GetOpenApiSpec(_ context.Context, _ GetOpenApiSpecRequestObject) (GetOpenApiSpecResponseObject, error) {
	return GetOpenApiSpec200ApplicationyamlResponse{
		Body:          bytes.NewReader(api.Spec),
		ContentLength: int64(len(api.Spec)),
	}, nil
}

func badRequest(w http.ResponseWriter, _ *http.Request, err error) {
	writeError(w, http.StatusBadRequest, err.Error())
}

func internalError(w http.ResponseWriter, _ *http.Request, err error) {
	if errors.Is(err, context.Canceled) {
		// client went away, nobody to answer
		return
	}
	log.Error().Err(err).Msg("could not handle request")
	writeError(w, http.StatusInternalServerError, "internal error")
}

func writeError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(models.Error{Message: msg}); err != nil {
		log.Error().Err(err).Msg("could not write response")
	}
}

func (w *WebhookServer) Listen(ctx context.Context, eventChan chan events.EventSyncRequest, wg *sync.WaitGroup) error {
	wg.Add(1)
	defer wg.Done()

	w.eventChan = eventChan

	if w.secretHash == nil {
		log.Warn().Msg("No secret configured for webhook_server, anyone who can reach it can trigger syncs")
	}

	handler, err := w.handler()
	if err != nil {
		return err
	}
	log.Info().Msgf("Serving API at %s%s", w.baseUrl, client.BasePath)

	server := http.Server{
		Addr:              w.address,
		Handler:           handler,
		ReadTimeout:       3 * time.Second,
		ReadHeaderTimeout: 3 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       30 * time.Second,
	}

	errChan := make(chan error)
	go func() {
		if w.IsTLSConfigured() {
			if err := server.ListenAndServeTLS(w.certFile, w.keyFile); err != nil && !errors.Is(err, http.ErrServerClosed) {
				errChan <- fmt.Errorf("can not start webhook_server server: %w", err)
			}
		} else {
			if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
				errChan <- fmt.Errorf("can not start webhook_server server: %w", err)
			}
		}
	}()

	select {
	case <-ctx.Done():
		w.shutdownOngoing.Store(true)

		log.Info().Msg("Stopping webhook_server server")
		// ctx is already cancelled, give in-flight requests a moment to finish
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return server.Shutdown(shutdownCtx)
	case err := <-errChan:
		return err
	}
}
