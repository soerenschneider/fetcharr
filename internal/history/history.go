package history

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/soerenschneider/fetcharr/internal/syncer"
)

// Entry describes a single sync run. It is written as one line of JSON.
type Entry struct {
	StartedAt   time.Time `json:"started_at"`
	FinishedAt  time.Time `json:"finished_at"`
	DurationSec float64   `json:"duration_s"`
	Syncer      string    `json:"syncer"`
	TriggeredBy []string  `json:"triggered_by,omitempty"`
	Success     bool      `json:"success"`
	Error       string    `json:"error,omitempty"`

	NumFiles                 int64    `json:"num_files"`
	NumTransferredFiles      int64    `json:"num_transferred_files"`
	NumCreatedFiles          int64    `json:"num_created_files"`
	NumDeletedFiles          int64    `json:"num_deleted_files"`
	TotalTransferredFileSize int64    `json:"total_transferred_file_size_bytes"`
	TotalBytesReceived       int64    `json:"total_bytes_received"`
	TotalBytesSent           int64    `json:"total_bytes_sent"`
	Files                    []string `json:"files,omitempty"`
}

// NewEntry builds an entry from the outcome of a sync. stats may be nil if the sync failed.
func NewEntry(syncerName string, triggeredBy []string, started, finished time.Time, stats *syncer.Stats, err error) Entry {
	entry := Entry{
		StartedAt:   started.UTC(),
		FinishedAt:  finished.UTC(),
		DurationSec: finished.Sub(started).Seconds(),
		Syncer:      syncerName,
		TriggeredBy: triggeredBy,
		Success:     err == nil,
	}

	if err != nil {
		entry.Error = err.Error()
	}

	if stats != nil {
		entry.NumFiles = stats.NumFiles
		entry.NumTransferredFiles = stats.NumTransferredFiles
		entry.NumCreatedFiles = stats.NumCreatedFiles
		entry.NumDeletedFiles = stats.NumDeletedFiles
		entry.TotalTransferredFileSize = stats.TotalTransferredFileSize
		entry.TotalBytesReceived = stats.TotalBytesReceived
		entry.TotalBytesSent = stats.TotalBytesSent
		entry.Files = stats.Files
	}

	return entry
}

// Recorder persists sync history.
type Recorder interface {
	Record(entry Entry) error
}

// JsonlRecorder appends each entry as a JSON line to a file.
type JsonlRecorder struct {
	path string
	mu   sync.Mutex
}

func NewJsonlRecorder(path string) (*JsonlRecorder, error) {
	if path == "" {
		return nil, errors.New("empty history file path supplied")
	}

	// fail early on startup instead of on the first sync
	dir := filepath.Dir(path)
	if info, err := os.Stat(dir); err != nil {
		return nil, fmt.Errorf("history file directory %q not accessible: %w", dir, err)
	} else if !info.IsDir() {
		return nil, fmt.Errorf("history file directory %q is not a directory", dir)
	}

	return &JsonlRecorder{path: path}, nil
}

// Record appends the entry. The file is opened per write so external rotation (e.g. logrotate) works without a restart.
func (r *JsonlRecorder) Record(entry Entry) error {
	data, err := json.Marshal(entry)
	if err != nil {
		return fmt.Errorf("could not marshal history entry: %w", err)
	}
	data = append(data, '\n')

	r.mu.Lock()
	defer r.mu.Unlock()

	f, err := os.OpenFile(r.path, os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0o640) // #nosec G304
	if err != nil {
		return fmt.Errorf("could not open history file: %w", err)
	}

	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		return fmt.Errorf("could not write history entry: %w", err)
	}

	return f.Close()
}
