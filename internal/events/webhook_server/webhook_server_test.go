package webhook_server

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/soerenschneider/fetcharr/api"
	"github.com/soerenschneider/fetcharr/internal/events"
	"github.com/soerenschneider/fetcharr/pkg/client"
	"github.com/soerenschneider/fetcharr/pkg/models"
)

type fakeHistory struct {
	entries []models.HistoryEntry
	err     error
	limit   int
}

func (f *fakeHistory) Latest(limit int) ([]models.HistoryEntry, error) {
	f.limit = limit
	return f.entries, f.err
}

// startServer serves the API and returns a generated client for it.
func startServer(t *testing.T, eventChan chan events.EventSyncRequest, clientOpts []client.ClientOption, opts ...WebhookServerOpts) (*client.ClientWithResponses, *httptest.Server) {
	t.Helper()

	server, err := New(":0", opts...)
	if err != nil {
		t.Fatal(err)
	}
	server.eventChan = eventChan

	handler, err := server.handler()
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(handler)
	t.Cleanup(ts.Close)

	c, err := client.New(ts.URL, clientOpts...)
	if err != nil {
		t.Fatal(err)
	}
	return c, ts
}

func TestRequestSync(t *testing.T) {
	tests := []struct {
		name       string
		eventChan  chan events.EventSyncRequest
		wantStatus int
		wantEvent  bool
	}{
		{name: "event accepted", eventChan: make(chan events.EventSyncRequest, 1), wantStatus: http.StatusAccepted, wantEvent: true},
		{name: "nobody reading events", eventChan: make(chan events.EventSyncRequest), wantStatus: http.StatusServiceUnavailable},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, _ := startServer(t, tt.eventChan, nil)

			resp, err := c.RequestSyncWithResponse(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			if resp.StatusCode() != tt.wantStatus {
				t.Errorf("status = %d, want %d", resp.StatusCode(), tt.wantStatus)
			}
			if tt.wantStatus == http.StatusServiceUnavailable && resp.JSON503 == nil {
				t.Errorf("expected error body, got %s", resp.Body)
			}
			if gotEvent := len(tt.eventChan) == 1; gotEvent != tt.wantEvent {
				t.Fatalf("event queued = %v, want %v", gotEvent, tt.wantEvent)
			}
			if tt.wantEvent {
				if event := <-tt.eventChan; event.Source != "webhook" || event.Metadata != "127.0.0.1" {
					t.Errorf("unexpected event %+v", event)
				}
			}
		})
	}
}

func TestUnknownRoutes(t *testing.T) {
	_, ts := startServer(t, make(chan events.EventSyncRequest, 1), nil)

	for _, tt := range []struct{ method, path string }{
		{http.MethodGet, "/api/v1/sync"},
		{http.MethodPost, "/webhook"},
	} {
		req, _ := http.NewRequest(tt.method, ts.URL+tt.path, nil)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusNotFound && resp.StatusCode != http.StatusMethodNotAllowed {
			t.Errorf("%s %s = %d, want 404 or 405", tt.method, tt.path, resp.StatusCode)
		}
	}
}

func TestSecret(t *testing.T) {
	const secret = "s3cr3t"
	eventChan := make(chan events.EventSyncRequest, 10)
	serverOpts := []WebhookServerOpts{WithSecret(secret), WithHistory(&fakeHistory{})}
	ctx := context.Background()

	header := func(value string) client.ClientOption {
		return client.WithRequestEditorFn(func(_ context.Context, req *http.Request) error {
			req.Header.Set("Authorization", value)
			return nil
		})
	}

	tests := []struct {
		name       string
		clientOpts []client.ClientOption
		wantStatus int
	}{
		{name: "no secret", wantStatus: http.StatusUnauthorized},
		{name: "wrong secret", clientOpts: []client.ClientOption{client.WithSecret("nope")}, wantStatus: http.StatusUnauthorized},
		{name: "wrong scheme", clientOpts: []client.ClientOption{header("Basic " + secret)}, wantStatus: http.StatusUnauthorized},
		{name: "lowercase scheme", clientOpts: []client.ClientOption{header("bearer " + secret)}, wantStatus: http.StatusAccepted},
		{name: "secret", clientOpts: []client.ClientOption{client.WithSecret(secret)}, wantStatus: http.StatusAccepted},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, _ := startServer(t, eventChan, tt.clientOpts, serverOpts...)

			sync, err := c.RequestSyncWithResponse(ctx)
			if err != nil {
				t.Fatal(err)
			}
			if sync.StatusCode() != tt.wantStatus {
				t.Errorf("sync status = %d, want %d", sync.StatusCode(), tt.wantStatus)
			}

			checkHistoryIsPublic(t, c)
			checkSpecIsPublic(t, c)
		})
	}
}

// checkHistoryIsPublic makes sure the secret only protects requesting a sync.
func checkHistoryIsPublic(t *testing.T, c *client.ClientWithResponses) {
	t.Helper()

	hist, err := c.GetHistoryWithResponse(context.Background(), &models.GetHistoryParams{})
	if err != nil {
		t.Fatal(err)
	}
	if hist.StatusCode() != http.StatusOK {
		t.Errorf("history status = %d, want %d", hist.StatusCode(), http.StatusOK)
	}
}

func checkSpecIsPublic(t *testing.T, c *client.ClientWithResponses) {
	t.Helper()

	spec, err := c.GetOpenApiSpecWithResponse(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if spec.StatusCode() != http.StatusOK || string(spec.Body) != string(api.Spec) {
		t.Errorf("spec status = %d", spec.StatusCode())
	}
}

func TestGetHistory(t *testing.T) {
	entries := []models.HistoryEntry{{Syncer: "rsync", Success: true, Files: []string{"a.iso"}}}
	intPtr := func(i int) *int { return &i }

	tests := []struct {
		name       string
		history    *fakeHistory
		limit      *int
		rawQuery   string
		wantStatus int
		wantLimit  int
	}{
		{name: "default limit", history: &fakeHistory{entries: entries}, wantStatus: http.StatusOK, wantLimit: defaultHistoryLimit},
		{name: "custom limit", history: &fakeHistory{entries: entries}, limit: intPtr(5), wantStatus: http.StatusOK, wantLimit: 5},
		{name: "limit too high", history: &fakeHistory{}, limit: intPtr(1001), wantStatus: http.StatusBadRequest},
		{name: "limit zero", history: &fakeHistory{}, limit: intPtr(0), wantStatus: http.StatusBadRequest},
		{name: "limit not a number", history: &fakeHistory{}, rawQuery: "limit=abc", wantStatus: http.StatusBadRequest},
		{name: "reading fails", history: &fakeHistory{err: errors.New("disk on fire")}, wantStatus: http.StatusInternalServerError},
		{name: "history disabled", wantStatus: http.StatusNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, _ := startServer(t, nil, rawQuery(tt.rawQuery), withFakeHistory(tt.history)...)

			resp, err := c.GetHistoryWithResponse(context.Background(), &models.GetHistoryParams{Limit: tt.limit})
			if err != nil {
				t.Fatal(err)
			}
			if resp.StatusCode() != tt.wantStatus {
				t.Fatalf("status = %d, want %d: %s", resp.StatusCode(), tt.wantStatus, resp.Body)
			}
			if ct := resp.ContentType(); ct != "application/json" {
				t.Errorf("content type = %q, want application/json", ct)
			}
			if tt.wantStatus != http.StatusOK {
				return
			}
			if tt.history.limit != tt.wantLimit {
				t.Errorf("limit = %d, want %d", tt.history.limit, tt.wantLimit)
			}
			if !reflect.DeepEqual(resp.JSON200, &models.History{Entries: entries}) {
				t.Errorf("unexpected body %s", resp.Body)
			}
		})
	}
}

func withFakeHistory(h *fakeHistory) []WebhookServerOpts {
	if h == nil {
		return nil
	}
	return []WebhookServerOpts{WithHistory(h)}
}

// rawQuery overrides the query, to send what the typed client can not.
func rawQuery(query string) []client.ClientOption {
	if query == "" {
		return nil
	}
	return []client.ClientOption{client.WithRequestEditorFn(func(_ context.Context, req *http.Request) error {
		req.URL.RawQuery = query
		return nil
	})}
}

func TestBasePathMatchesSpec(t *testing.T) {
	basePath, err := api.BasePath()
	if err != nil {
		t.Fatal(err)
	}
	if basePath != client.BasePath {
		t.Errorf("client.BasePath = %q, spec says %q", client.BasePath, basePath)
	}

	protected, err := api.ProtectedOperations()
	if err != nil {
		t.Fatal(err)
	}
	if want := []api.Operation{{Method: http.MethodPost, Path: "/sync"}}; !reflect.DeepEqual(protected, want) {
		t.Errorf("protected operations = %v, want %v", protected, want)
	}
}

func TestBaseUrl(t *testing.T) {
	const secret = "s3cr3t"
	eventChan := make(chan events.EventSyncRequest, 1)
	ctx := context.Background()

	_, ts := startServer(t, eventChan, nil, WithBaseUrl("/fetcharr"), WithSecret(secret))

	// the client takes the base url as part of the address
	c, err := client.New(ts.URL+"/fetcharr/", client.WithSecret(secret))
	if err != nil {
		t.Fatal(err)
	}

	sync, err := c.RequestSyncWithResponse(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if sync.StatusCode() != http.StatusAccepted || len(eventChan) != 1 {
		t.Errorf("sync status = %d, events = %d", sync.StatusCode(), len(eventChan))
	}

	// the public spec route honours the base url, too
	noSecret, err := client.New(ts.URL + "/fetcharr")
	if err != nil {
		t.Fatal(err)
	}
	checkSpecIsPublic(t, noSecret)

	// without the base url there is nothing
	unprefixed, err := client.New(ts.URL, client.WithSecret(secret))
	if err != nil {
		t.Fatal(err)
	}
	resp, err := unprefixed.GetOpenApiSpecWithResponse(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode() != http.StatusNotFound {
		t.Errorf("unprefixed status = %d, want 404", resp.StatusCode())
	}
}

func TestWithBaseUrl(t *testing.T) {
	for _, tt := range []struct {
		baseUrl string
		wantErr bool
	}{
		{baseUrl: "/fetcharr"},
		{baseUrl: "/apps/fetcharr"},
		{baseUrl: "", wantErr: true},
		{baseUrl: "/", wantErr: true},
		{baseUrl: "fetcharr", wantErr: true},
		{baseUrl: "/fetcharr/", wantErr: true},
		{baseUrl: "/a//b", wantErr: true},
		{baseUrl: "/a/../b", wantErr: true},
		{baseUrl: "/{x}", wantErr: true},
		{baseUrl: "/a b", wantErr: true},
	} {
		if _, err := New(":0", WithBaseUrl(tt.baseUrl)); (err != nil) != tt.wantErr {
			t.Errorf("WithBaseUrl(%q) error = %v, wantErr %v", tt.baseUrl, err, tt.wantErr)
		}
	}
}

func TestHealthz(t *testing.T) {
	// neither the secret nor the base url apply to healthz
	server, err := New(":0", WithSecret("s3cr3t"), WithBaseUrl("/fetcharr"))
	if err != nil {
		t.Fatal(err)
	}
	handler, err := server.handler()
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(handler)
	t.Cleanup(ts.Close)

	check := func(method string, wantStatus int) {
		t.Helper()
		req, _ := http.NewRequest(method, ts.URL+healthzPath, nil)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		_ = resp.Body.Close()
		if resp.StatusCode != wantStatus {
			t.Errorf("%s %s = %d, want %d", method, healthzPath, resp.StatusCode, wantStatus)
		}
	}

	check(http.MethodGet, http.StatusOK)
	check(http.MethodHead, http.StatusOK)
	check(http.MethodPost, http.StatusMethodNotAllowed)

	server.shutdownOngoing.Store(true)
	check(http.MethodGet, http.StatusServiceUnavailable)
}

// TestHealthzNotInSpec makes sure healthz stays an internal endpoint, clients should not call it.
func TestHealthzNotInSpec(t *testing.T) {
	if strings.Contains(string(api.Spec), healthzPath) {
		t.Errorf("%s must not be part of the API spec", healthzPath)
	}
}
