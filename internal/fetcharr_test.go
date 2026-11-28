package internal

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus/testutil"
	"github.com/soerenschneider/fetcharr/internal/events"
	"github.com/soerenschneider/fetcharr/internal/metrics"
	"github.com/soerenschneider/fetcharr/internal/syncer"
)

// fakeSyncer signals each sync start on started and blocks until release receives a value.
type fakeSyncer struct {
	started chan struct{}
	release chan struct{}
}

func newFakeSyncer() *fakeSyncer {
	return &fakeSyncer{
		started: make(chan struct{}, 10),
		release: make(chan struct{}),
	}
}

func (f *fakeSyncer) NeedsSync(_ context.Context) bool {
	return true
}

func (f *fakeSyncer) Sync(ctx context.Context) (*syncer.Stats, error) {
	f.started <- struct{}{}
	select {
	case <-f.release:
	case <-ctx.Done():
	}
	return &syncer.Stats{}, nil
}

func (f *fakeSyncer) Name() string {
	return "fake"
}

func startFetcharr(t *testing.T, s syncer.Syncer, cooldown time.Duration) chan events.EventSyncRequest {
	t.Helper()

	eventChan := make(chan events.EventSyncRequest)
	app, err := NewFetcharr(s, eventChan, WithCooldownTimer(cooldown))
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	wg := &sync.WaitGroup{}
	go func() {
		_ = app.Start(ctx, wg)
	}()

	t.Cleanup(func() {
		cancel()
		wg.Wait()
	})

	return eventChan
}

func sendEvent(t *testing.T, eventChan chan events.EventSyncRequest) {
	t.Helper()

	select {
	case eventChan <- events.EventSyncRequest{Source: "test"}:
	case <-time.After(time.Second):
		t.Fatal("event was not accepted")
	}
}

func expectSyncStart(t *testing.T, s *fakeSyncer, within time.Duration) {
	t.Helper()

	select {
	case <-s.started:
	case <-time.After(within):
		t.Fatal("expected sync to start")
	}
}

func expectNoSyncStart(t *testing.T, s *fakeSyncer, within time.Duration) {
	t.Helper()

	select {
	case <-s.started:
		t.Fatal("unexpected sync")
	case <-time.After(within):
	}
}

func TestEventsDuringSyncQueueOneMoreSync(t *testing.T) {
	s := newFakeSyncer()
	eventChan := startFetcharr(t, s, 0)

	sendEvent(t, eventChan)
	expectSyncStart(t, s, time.Second)

	// several events while syncing are coalesced into a single follow-up sync
	coalesced := metrics.EventsIgnored.WithLabelValues("test")
	before := testutil.ToFloat64(coalesced)
	for i := 0; i < 3; i++ {
		sendEvent(t, eventChan)
	}

	// A completed send only means the event loop received the event. Wait until the last two have been handled, an
	// event handled after the follow-up sync started would rightly queue yet another sync.
	deadline := time.Now().Add(time.Second)
	for testutil.ToFloat64(coalesced)-before < 2 {
		if time.Now().After(deadline) {
			t.Fatal("events were not coalesced")
		}
		time.Sleep(time.Millisecond)
	}
	s.release <- struct{}{}

	expectSyncStart(t, s, time.Second)
	s.release <- struct{}{}

	expectNoSyncStart(t, s, 200*time.Millisecond)
}

func TestCooldownDelaysInsteadOfDroppingSync(t *testing.T) {
	const cooldown = 300 * time.Millisecond

	s := newFakeSyncer()
	eventChan := startFetcharr(t, s, cooldown)

	sendEvent(t, eventChan)
	expectSyncStart(t, s, time.Second)
	s.release <- struct{}{}
	finished := time.Now()

	sendEvent(t, eventChan)
	expectSyncStart(t, s, time.Second)

	if elapsed := time.Since(finished); elapsed < cooldown {
		t.Errorf("sync started %v after the previous one, want at least %v", elapsed, cooldown)
	}
	s.release <- struct{}{}
}

func TestNoSyncWithoutEvents(t *testing.T) {
	s := newFakeSyncer()
	startFetcharr(t, s, 0)

	expectNoSyncStart(t, s, 200*time.Millisecond)
}
