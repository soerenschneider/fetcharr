package hooks

import (
	"context"

	"github.com/rs/zerolog/log"
	"github.com/soerenschneider/fetcharr/internal/config"
	"github.com/soerenschneider/fetcharr/internal/metrics"
	"github.com/soerenschneider/fetcharr/internal/syncer"
	"go.uber.org/multierr"
)

type HookData struct {
	Stage config.Stage
	Err   error
	Stats *syncer.Stats
}

type Hook interface {
	Run(ctx context.Context, data *HookData) error
	config.HookConfig
}

type HookExectuor struct {
	hooks []Hook
}

func NewHookExecutor(hooks ...Hook) (*HookExectuor, error) {
	return &HookExectuor{
		hooks: hooks,
	}, nil
}

func (h *HookExectuor) HasHooksDefined() bool {
	return len(h.hooks) > 0
}

func (h *HookExectuor) Run(ctx context.Context, data *HookData) error {
	var errs error
	for _, hook := range h.hooks {
		if hook.GetStage() == data.Stage {
			metrics.HookRuns.WithLabelValues(string(data.Stage), hook.GetName()).Inc()

			log.Info().Str("hook", hook.GetName()).Msg("Running hook")
			if err := hook.Run(ctx, data); err != nil {
				metrics.HookError.WithLabelValues(string(data.Stage), hook.GetName()).Inc()
				errs = multierr.Append(errs, err)
				if hook.ExitOnErr() && data.Stage == config.PRE {
					log.Fatal().Err(err).Str("hook", hook.GetName()).Msg("exiting due to failed pre-hook marked as 'exit on error'")
				}
			}
		}
	}

	return errs
}
