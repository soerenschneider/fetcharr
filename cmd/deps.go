package main

import (
	"errors"

	"github.com/rs/zerolog/log"
	"github.com/soerenschneider/fetcharr/internal"
	"github.com/soerenschneider/fetcharr/internal/config"
	"github.com/soerenschneider/fetcharr/internal/events"
	"github.com/soerenschneider/fetcharr/internal/history"
	"github.com/soerenschneider/fetcharr/internal/syncer"
	"github.com/soerenschneider/fetcharr/internal/syncer/rsync"
)

func buildSyncer(conf *config.Config) (syncer.Syncer, error) {
	if conf.SyncerImpl == "rsync" {
		return buildRsync(conf)
	}

	return nil, errors.New("unknown syncer")
}

func buildHistory(conf *config.Config) (*history.JsonlRecorder, error) {
	if len(conf.HistoryFile) == 0 {
		return nil, nil
	}

	log.Info().Msgf("Recording sync history to %s", conf.HistoryFile)
	return history.NewJsonlRecorder(conf.HistoryFile)
}

func buildApp(conf *config.Config, syncImpl syncer.Syncer, events chan events.EventSyncRequest, recorder history.Recorder) (*internal.Fetcharr, error) {
	var opts []internal.FetcharrOpts

	if conf.Timeout != 0 {
		log.Info().Msgf("Sync timeout set to %s", conf.Timeout)
		opts = append(opts, internal.WithTimeout(conf.Timeout))
	}

	if conf.CooldownTimer != 0 {
		log.Info().Msgf("Cooldown timer set to %s", conf.CooldownTimer)
		opts = append(opts, internal.WithCooldownTimer(conf.CooldownTimer))
	}

	if len(conf.Hooks) > 0 {
		hooks, err := buildHooks(conf.Hooks)
		if err != nil {
			return nil, err
		}
		opts = append(opts, internal.WithHooks(hooks))
	}

	if recorder != nil {
		opts = append(opts, internal.WithHistory(recorder))
	}

	return internal.NewFetcharr(syncImpl, events, opts...)
}

func buildRsync(conf *config.Config) (*rsync.Rsync, error) {
	var opts []rsync.RsyncOpt

	if len(conf.Rsync.BandwidthLimit) > 0 {
		opts = append(opts, rsync.BandwidthLimit(conf.Rsync.BandwidthLimit))
	}

	if len(conf.Rsync.ExcludePattern) > 0 {
		opts = append(opts, rsync.Exclude(conf.Rsync.ExcludePattern))
	}

	if conf.Rsync.RemoveSourceFiles {
		opts = append(opts, rsync.RemoveSourceFiles())
	}

	if len(conf.Rsync.RemoteShell) > 0 {
		opts = append(opts, rsync.RemoteShell(conf.Rsync.RemoteShell))
	}

	if len(conf.Rsync.Chmod) > 0 {
		opts = append(opts, rsync.Chmod(conf.Rsync.Chmod))
	}

	return rsync.New(conf.Rsync.Host, conf.Rsync.RemoteDir, conf.Rsync.LocalDir, opts...)
}
