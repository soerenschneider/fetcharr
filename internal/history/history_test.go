package history

import (
	"bufio"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/soerenschneider/fetcharr/internal/syncer"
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

	for _, entry := range []Entry{success, failure} {
		if err := recorder.Record(entry); err != nil {
			t.Fatal(err)
		}
	}

	got := readEntries(t, path)
	want := []Entry{
		{
			StartedAt:                started,
			FinishedAt:               finished,
			DurationSec:              90,
			Syncer:                   "rsync",
			TriggeredBy:              []string{"webhook_server"},
			Success:                  true,
			NumTransferredFiles:      2,
			TotalTransferredFileSize: 2048,
			Files:                    []string{"a.iso", "b.iso"},
		},
		{
			StartedAt:   started,
			FinishedAt:  finished,
			DurationSec: 90,
			Syncer:      "rsync",
			Error:       "boom",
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

func readEntries(t *testing.T, path string) []Entry {
	t.Helper()

	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	var entries []Entry
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		var e Entry
		if err := json.Unmarshal(scanner.Bytes(), &e); err != nil {
			t.Fatalf("line is not valid json: %v", err)
		}
		entries = append(entries, e)
	}
	return entries
}
