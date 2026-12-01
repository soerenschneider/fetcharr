package history

import (
	"bufio"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"testing"
	"time"

	"github.com/soerenschneider/fetcharr/internal/syncer"
	"github.com/soerenschneider/fetcharr/pkg/models"
)

func TestJsonlRecorder_Record(t *testing.T) {
	path := filepath.Join(t.TempDir(), "history.jsonl")
	recorder, err := NewJsonlRecorder(path)
	if err != nil {
		t.Fatal(err)
	}

	started := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	finished := started.Add(90 * time.Second)

	success := NewEntry("rsync", []string{"webhook_server"}, started, finished, &syncer.Stats{
		NumTransferredFiles:      2,
		TotalTransferredFileSize: 2048,
		Files:                    []string{"a.iso", "b.iso"},
	}, nil)
	failure := NewEntry("rsync", nil, started, finished, nil, errors.New("boom"))

	for _, entry := range []models.HistoryEntry{success, failure} {
		if err := recorder.Record(entry); err != nil {
			t.Fatal(err)
		}
	}

	got := readEntries(t, path)
	want := []models.HistoryEntry{
		{
			StartedAt:                     started,
			FinishedAt:                    finished,
			DurationS:                     90,
			Syncer:                        "rsync",
			TriggeredBy:                   []string{"webhook_server"},
			Success:                       true,
			NumTransferredFiles:           2,
			TotalTransferredFileSizeBytes: 2048,
			Files:                         []string{"a.iso", "b.iso"},
		},
		{
			StartedAt:  started,
			FinishedAt: finished,
			DurationS:  90,
			Syncer:     "rsync",
			Error:      "boom",
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestNewJsonlRecorder_InvalidDir(t *testing.T) {
	if _, err := NewJsonlRecorder(filepath.Join(t.TempDir(), "missing", "history.jsonl")); err == nil {
		t.Fatal("expected error for missing directory")
	}

	if _, err := NewJsonlRecorder(""); err == nil {
		t.Fatal("expected error for empty path")
	}
}

func readEntries(t *testing.T, path string) []models.HistoryEntry {
	t.Helper()

	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	var entries []models.HistoryEntry
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		var e models.HistoryEntry
		if err := json.Unmarshal(scanner.Bytes(), &e); err != nil {
			t.Fatalf("line is not valid json: %v", err)
		}
		entries = append(entries, e)
	}
	return entries
}

func TestJsonlRecorder_Latest(t *testing.T) {
	path := filepath.Join(t.TempDir(), "history.jsonl")
	recorder, err := NewJsonlRecorder(path)
	if err != nil {
		t.Fatal(err)
	}

	for i := range 5 {
		if err := recorder.Record(models.HistoryEntry{Syncer: strconv.Itoa(i)}); err != nil {
			t.Fatal(err)
		}
	}

	// a line cut off by a crash must not break reading
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND, 0)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = f.WriteString(`{"syncer":"tru` + "\n")
	_ = f.Close()

	tests := []struct {
		limit int
		want  []string
	}{
		{limit: 1, want: []string{"4"}},
		{limit: 3, want: []string{"4", "3", "2"}},
		{limit: 100, want: []string{"4", "3", "2", "1", "0"}},
	}
	for _, tt := range tests {
		got, err := recorder.Latest(tt.limit)
		if err != nil {
			t.Fatal(err)
		}
		var syncers []string
		for _, e := range got {
			syncers = append(syncers, e.Syncer)
		}
		if !reflect.DeepEqual(syncers, tt.want) {
			t.Errorf("Latest(%d) = %v, want %v", tt.limit, syncers, tt.want)
		}
	}
}

func TestJsonlRecorder_LatestEdgeCases(t *testing.T) {
	recorder, err := NewJsonlRecorder(filepath.Join(t.TempDir(), "history.jsonl"))
	if err != nil {
		t.Fatal(err)
	}

	// a missing file is an empty history
	if got, err := recorder.Latest(10); err != nil || len(got) != 0 {
		t.Fatalf("Latest() on missing file = %v, %v, want empty", got, err)
	}

	if _, err := recorder.Latest(0); err == nil {
		t.Error("expected error for limit 0")
	}
}
