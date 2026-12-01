package internal

import (
	"context"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus/testutil"
	"github.com/soerenschneider/fetcharr/internal/events"
	"github.com/soerenschneider/fetcharr/internal/metrics"
	"github.com/soerenschneider/fetcharr/internal/syncer"
	"github.com/soerenschneider/fetcharr/pkg/models"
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

func startFetcharr(t *testing.T, s syncer.Syncer, cooldown time.Duration, opts ...FetcharrOpts) chan events.EventSyncRequest {
	t.Helper()

	eventChan := make(chan events.EventSyncRequest)
	app, err := NewFetcharr(s, eventChan, append([]FetcharrOpts{WithCooldownTimer(cooldown)}, opts...)...)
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
	sendEventFrom(t, eventChan, "test")
}

func sendEventFrom(t *testing.T, eventChan chan events.EventSyncRequest, source string) {
	t.Helper()

	select {
	case eventChan <- events.EventSyncRequest{Source: source}:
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

type fakeRecorder struct {
	entries chan models.HistoryEntry
}

func (f *fakeRecorder) Record(entry models.HistoryEntry) error {
	f.entries <- entry
	return nil
}

func TestSyncIsRecordedInHistory(t *testing.T) {
	s := newFakeSyncer()
	recorder := &fakeRecorder{entries: make(chan models.HistoryEntry, 10)}
	eventChan := startFetcharr(t, s, 0, WithHistory(recorder))

	sendEventFrom(t, eventChan, "ticker")
	expectSyncStart(t, s, time.Second)

	// events while syncing are covered by the follow-up sync, duplicates are only listed once
	coalesced := metrics.EventsIgnored.WithLabelValues("kafka")
	before := testutil.ToFloat64(coalesced)
	sendEventFrom(t, eventChan, "webhook_server")
	sendEventFrom(t, eventChan, "kafka")
	sendEventFrom(t, eventChan, "kafka")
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

	for _, want := range [][]string{{"ticker"}, {"webhook_server", "kafka"}} {
		select {
		case entry := <-recorder.entries:
			if !entry.Success || entry.Syncer != "fake" || !slices.Equal(entry.TriggeredBy, want) {
				t.Errorf("unexpected entry %+v, want triggered_by %v", entry, want)
			}
		case <-time.After(time.Second):
			t.Fatal("expected history entry")
		}
	}
}
