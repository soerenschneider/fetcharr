package internal

import (
	"context"
	"errors"
	"slices"
	"sync"
	"time"

	"github.com/rs/zerolog/log"
	"github.com/soerenschneider/fetcharr/internal/config"
	"github.com/soerenschneider/fetcharr/internal/events"
	"github.com/soerenschneider/fetcharr/internal/history"
	"github.com/soerenschneider/fetcharr/internal/hooks"
	"github.com/soerenschneider/fetcharr/internal/metrics"
	"github.com/soerenschneider/fetcharr/internal/syncer"
	"go.uber.org/multierr"
)

const defaultSyncerTimeout = 12 * time.Hour
const defaultCooldownDuration = 30 * time.Second

type timeSource interface {
	Now() time.Time
}

type defaultTimeSource struct{}

func (t *defaultTimeSource) Now() time.Time {
	return time.Now()
}

type Fetcharr struct {
	syncer        syncer.Syncer
	once          sync.Once
	syncerTimeout time.Duration

	// cooldownTimer is the minimum duration between the end of a sync and the start of the next one.
	cooldownTimer time.Duration

	eventChan chan events.EventSyncRequest
	// pending holds at most one queued sync, events arriving while a sync is already queued are coalesced into it.
	pending chan struct{}

	// triggers collects the distinct sources of the events covered by the next sync.
	triggers   []string
	triggersMu sync.Mutex

	timeSource timeSource
	hooks      hooks.HookExectuor
	history    history.Recorder
}

type FetcharrOpts func(*Fetcharr) error

func NewFetcharr(syncer syncer.Syncer, events chan events.EventSyncRequest, opts ...FetcharrOpts) (*Fetcharr, error) {
	if syncer == nil {
		return nil, errors.New("emtpy syncer supplied")
	}

	runner := &Fetcharr{
		syncer:        syncer,
		syncerTimeout: defaultSyncerTimeout,
		eventChan:     events,
		pending:       make(chan struct{}, 1),
		cooldownTimer: defaultCooldownDuration,
		timeSource:    &defaultTimeSource{},
	}

	var errs error
	for _, opt := range opts {
		if err := opt(runner); err != nil {
			errs = multierr.Append(errs, err)
		}
	}

	return runner, errs
}

func (r *Fetcharr) Start(ctx context.Context, wg *sync.WaitGroup) error {
	if wg == nil {
		return errors.New("empty waitgroup supplied")
	}

	r.once.Do(func() {
		// one for the event loop below, one for the sync loop
		wg.Add(2)
		defer wg.Done()

		go r.syncLoop(ctx, wg)

		for {
			select {
			case event := <-r.eventChan:
				r.handleEvent(event)
			case <-ctx.Done():
				log.Info().Msg("Stopping runner...")
				return
			}
		}
	})

	return nil
}

// handleEvent queues a sync without blocking, so a running sync never holds up event sources.
func (r *Fetcharr) handleEvent(event events.EventSyncRequest) {
	metrics.EventsReceived.WithLabelValues(event.Source).Inc()
	metrics.EventReceivedTimestamp.WithLabelValues(event.Source).SetToCurrentTime()
	r.addTrigger(event.Source)

	select {
	case r.pending <- struct{}{}:
		log.Debug().Str("event_source", event.Source).Msg("Queued sync")
	default:
		metrics.EventsIgnored.WithLabelValues(event.Source).Inc()
		log.Info().Str("event_source", event.Source).Msg("Sync already queued, coalescing event")
	}
}

func (r *Fetcharr) addTrigger(source string) {
	r.triggersMu.Lock()
	defer r.triggersMu.Unlock()
	if !slices.Contains(r.triggers, source) {
		r.triggers = append(r.triggers, source)
	}
}

func (r *Fetcharr) takeTriggers() []string {
	r.triggersMu.Lock()
	defer r.triggersMu.Unlock()
	triggers := r.triggers
	r.triggers = nil
	return triggers
}

// syncLoop runs queued syncs one at a time, keeping at least cooldownTimer between them.
func (r *Fetcharr) syncLoop(ctx context.Context, wg *sync.WaitGroup) {
	defer wg.Done()

	var lastSyncFinished time.Time
	for {
		select {
		case <-r.pending:
		case <-ctx.Done():
			return
		}

		if wait := r.cooldownTimer - time.Since(lastSyncFinished); wait > 0 {
			log.Info().Msgf("In cooldown phase, delaying sync by %v", wait.Round(time.Second))
			select {
			case <-time.After(wait):
			case <-ctx.Done():
				return
			}
		}

		// Events received up to this point are covered by the upcoming sync, events received
		// while syncing queue another one.
		select {
		case <-r.pending:
		default:
		}

		r.runSync(ctx, r.takeTriggers())
		lastSyncFinished = time.Now()
	}
}

func (r *Fetcharr) runSync(ctx context.Context, triggers []string) {
	metrics.MostRecentSync.SetToCurrentTime()
	ctx, cancel := context.WithTimeout(ctx, r.syncerTimeout)
	defer cancel()

	if r.hooks.HasHooksDefined() {
		hookData := &hooks.HookData{
			Stage: config.PRE,
			Err:   nil,
			Stats: nil,
		}
		err := r.hooks.Run(ctx, hookData)
		if err != nil {
			log.Error().Err(err).Msg("errors while running pre hooks")
		}
	}

	log.Info().Msg("Starting sync")
	timeStarted := r.timeSource.Now()
	stats, err := r.syncer.Sync(ctx)
	if err != nil {
		log.Error().Err(err).Msg("Error while syncing")
		metrics.RunnerErrors.WithLabelValues(r.syncer.Name()).Inc()
	} else {
		timeTotal := time.Since(timeStarted)
		metrics.SyncTime.Set(timeTotal.Seconds())
		log.Info().Msgf("Finished sync, transferred %d files (%s) in %v", stats.NumTransferredFiles, stats.TotalBytesReceivedHumanized, timeTotal)
	}

	if r.history != nil {
		entry := history.NewEntry(r.syncer.Name(), triggers, timeStarted, r.timeSource.Now(), stats, err)
		if err := r.history.Record(entry); err != nil {
			metrics.HistoryErrors.Inc()
			log.Error().Err(err).Msg("could not record sync history")
		}
	}

	if r.hooks.HasHooksDefined() {
		hookData := &hooks.HookData{
			Stage: detectStage(err, stats),
			Err:   err,
			Stats: stats,
		}
		err := r.hooks.Run(ctx, hookData)
		if err != nil {
			log.Error().Err(err).Msg("errors while running post hooks")
		}
	}
}

func detectStage(err error, stats *syncer.Stats) config.Stage {
	if err != nil {
		return config.POST_FAILURE
	}

	if stats.NumTransferredFiles > 0 {
		return config.POST_SUCCESS_TRANSFER
	}

	return config.POST_SUCCESS
}
