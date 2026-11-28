package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"
)

// savedWatch is the on-disk form of a stopwatch. A running watch stores the
// wall-clock time it was started; see loadState for how that is restored.
type savedWatch struct {
	Name      string        `json:"name"`
	Elapsed   time.Duration `json:"elapsed_ns"`
	Running   bool          `json:"running"`
	StartedAt time.Time     `json:"started_at,omitzero"`
}

type savedState struct {
	Watches []savedWatch `json:"watches"`
	Cursor  int          `json:"cursor"`
	SavedAt time.Time    `json:"saved_at"`
}

// defaultStatePath follows the XDG base directory spec:
// $XDG_STATE_HOME/multistop/state.json, falling back to ~/.local/state.
func defaultStatePath() (string, error) {
	dir := os.Getenv("XDG_STATE_HOME")
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		dir = filepath.Join(home, ".local", "state")
	}
	return filepath.Join(dir, "multistop", "state.json"), nil
}

// loadState reads the saved stopwatches. A missing file is not an error: it
// returns ok=false so the caller can start fresh.
//
// Stopwatches don't count while the app is closed: a watch that was running
// is restored paused, with the time it had run up to the last save.
func loadState(path string) (watches []*stopwatch, cursor int, ok bool, err error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, 0, false, nil
	}
	if err != nil {
		return nil, 0, false, err
	}

	var st savedState
	if err := json.Unmarshal(data, &st); err != nil {
		return nil, 0, false, err
	}

	for _, w := range st.Watches {
		elapsed := w.Elapsed
		if w.Running && st.SavedAt.After(w.StartedAt) {
			elapsed += st.SavedAt.Sub(w.StartedAt)
		}
		watches = append(watches, &stopwatch{name: w.Name, elapsed: elapsed})
	}
	cursor = max(0, min(st.Cursor, len(watches)-1))
	return watches, cursor, true, nil
}

// saveState writes to a temp file and renames it into place, so a crash
// mid-write never leaves a truncated state file behind.
func saveState(path string, watches []*stopwatch, cursor int) error {
	st := savedState{Watches: []savedWatch{}, Cursor: cursor, SavedAt: time.Now()}
	for _, w := range watches {
		sw := savedWatch{Name: w.name, Elapsed: w.elapsed, Running: w.running}
		if w.running {
			sw.StartedAt = w.startedAt
		}
		st.Watches = append(st.Watches, sw)
	}

	data, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".state-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
