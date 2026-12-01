package history

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/rs/zerolog/log"
	"github.com/soerenschneider/fetcharr/internal/syncer"
	"github.com/soerenschneider/fetcharr/pkg/models"
)

// maxLineSize caps a single history line, a sync with many transferred files results in a long line.
const maxLineSize = 16 * 1024 * 1024

// NewEntry builds a history entry from the outcome of a sync. stats may be nil if the sync failed.
func NewEntry(syncerName string, triggeredBy []string, started, finished time.Time, stats *syncer.Stats, err error) models.HistoryEntry {
	entry := models.HistoryEntry{
		StartedAt:   started.UTC(),
		FinishedAt:  finished.UTC(),
		DurationS:   finished.Sub(started).Seconds(),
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
		entry.TotalTransferredFileSizeBytes = stats.TotalTransferredFileSize
		entry.TotalBytesReceived = stats.TotalBytesReceived
		entry.TotalBytesSent = stats.TotalBytesSent
		entry.Files = stats.Files
	}

	return entry
}

// Recorder persists sync history.
type Recorder interface {
	Record(entry models.HistoryEntry) error
}

// Reader reads sync history.
type Reader interface {
	// Latest returns up to limit of the most recent entries, newest first.
	Latest(limit int) ([]models.HistoryEntry, error)
}

// JsonlRecorder appends each entry as a JSON line to a file. Entries use the API model, so the file format and the
// history API stay the same.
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
func (r *JsonlRecorder) Record(entry models.HistoryEntry) error {
	data, err := json.Marshal(entry)
	if err != nil {
		return fmt.Errorf("could not marshal history entry: %w", err)
	}
	data = append(data, '\n')

	r.mu.Lock()
	defer r.mu.Unlock()

	// read access is needed to check how the file ends, writes still always go to the end
	f, err := os.OpenFile(r.path, os.O_RDWR|os.O_APPEND|os.O_CREATE, 0o640) // #nosec G304
	if err != nil {
		return fmt.Errorf("could not open history file: %w", err)
	}

	// A crash during a write can leave a partial line. Appending to it would merge the new entry into the broken line
	// and lose it as well, so start a new line instead. The partial line is skipped when reading.
	terminated, err := endsWithNewline(f)
	if err != nil {
		_ = f.Close()
		return fmt.Errorf("could not check history file: %w", err)
	}
	if !terminated {
		data = append([]byte{'\n'}, data...)
	}

	// a single write, so a crash can at most cut off this entry
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		return fmt.Errorf("could not write history entry: %w", err)
	}

	return f.Close()
}

// endsWithNewline reports whether f is empty or its last byte is a newline.
func endsWithNewline(f *os.File) (bool, error) {
	info, err := f.Stat()
	if err != nil {
		return false, err
	}
	if info.Size() == 0 {
		return true, nil
	}

	last := make([]byte, 1)
	if _, err := f.ReadAt(last, info.Size()-1); err != nil {
		return false, err
	}
	return last[0] == '\n', nil
}

// Latest returns up to limit of the most recent entries, newest first. Lines that can not be parsed, e.g. a line cut
// off by a crash, are skipped. A missing file means no sync has been recorded yet.
func (r *JsonlRecorder) Latest(limit int) ([]models.HistoryEntry, error) {
	if limit <= 0 {
		return nil, errors.New("limit must be positive")
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	f, err := os.Open(r.path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return []models.HistoryEntry{}, nil
		}
		return nil, fmt.Errorf("could not open history file: %w", err)
	}
	defer func() {
		_ = f.Close()
	}()

	// ring buffer holding the last limit entries
	ring := make([]models.HistoryEntry, limit)
	count := 0

	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 64*1024), maxLineSize)
	lineNum := 0
	for scanner.Scan() {
		lineNum++
		var entry models.HistoryEntry
		if err := json.Unmarshal(scanner.Bytes(), &entry); err != nil {
			log.Warn().Err(err).Int("line", lineNum).Msg("skipping invalid history line")
			continue
		}
		ring[count%limit] = entry
		count++
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("could not read history file: %w", err)
	}

	n := min(count, limit)
	entries := make([]models.HistoryEntry, 0, n)
	for i := 1; i <= n; i++ {
		entries = append(entries, ring[(count-i)%limit])
	}
	return entries, nil
}
