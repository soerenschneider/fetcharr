package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

const runnerSubsystem = "runner"

var (
	SyncTime = promauto.NewGauge(prometheus.GaugeOpts{
		Namespace: namespace,
		Subsystem: runnerSubsystem,
		Name:      "sync_seconds",
	})

	HookRuns = promauto.NewCounterVec(prometheus.CounterOpts{
		Namespace: namespace,
		Subsystem: runnerSubsystem,
		Name:      "hook_runs_total",
	}, []string{"type", "name"})

	HookError = promauto.NewCounterVec(prometheus.CounterOpts{
		Namespace: namespace,
		Subsystem: runnerSubsystem,
		Name:      "hook_errors_total",
	}, []string{"type", "name"})

	MostRecentSync = promauto.NewGauge(prometheus.GaugeOpts{
		Namespace: namespace,
		Subsystem: runnerSubsystem,
		Name:      "sync_timestamp_seconds",
	})

	HistoryErrors = promauto.NewCounter(prometheus.CounterOpts{
		Namespace: namespace,
		Subsystem: runnerSubsystem,
		Name:      "history_errors_total",
		Help:      "Errors while writing the sync history",
	})

	RunnerErrors = promauto.NewCounterVec(prometheus.CounterOpts{
		Namespace: namespace,
		Subsystem: runnerSubsystem,
		Name:      "sync_errors_total",
	}, []string{"impl"})
)
