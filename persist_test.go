package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestSaveLoadRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub", "state.json")
	started := time.Now().Add(-time.Minute)
	in := []*stopwatch{
		{name: "paused", elapsed: 90 * time.Second},
		{name: "running", elapsed: 5 * time.Second, running: true, startedAt: started},
	}
	if err := saveState(path, in, 1); err != nil {
		t.Fatal(err)
	}

	out, cursor, ok, err := loadState(path)
	if err != nil || !ok {
		t.Fatalf("load: ok=%v err=%v", ok, err)
	}
	if cursor != 1 || len(out) != 2 {
		t.Fatalf("got cursor=%d len=%d", cursor, len(out))
	}
	if out[0].name != "paused" || out[0].elapsed != 90*time.Second || out[0].running {
		t.Errorf("paused watch: %+v", out[0])
	}
	// The running watch comes back paused at the time it had reached when
	// saved, and doesn't count the time since.
	if out[1].running {
		t.Errorf("running watch was restored running: %+v", out[1])
	}
	if d := out[1].elapsed; d < 65*time.Second || d > 66*time.Second {
		t.Errorf("running watch elapsed = %v, want ~65s", d)
	}
}

func TestLoadMissingFile(t *testing.T) {
	_, _, ok, err := loadState(filepath.Join(t.TempDir(), "nope.json"))
	if ok || err != nil {
		t.Fatalf("ok=%v err=%v", ok, err)
	}
}

func TestLoadCorruptFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	os.WriteFile(path, []byte("{not json"), 0o644)
	if _, _, _, err := loadState(path); err == nil {
		t.Fatal("expected error")
	}
}

func TestLoadClampsCursor(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	os.WriteFile(path, []byte(`{"watches":[{"name":"a"}],"cursor":7}`), 0o644)
	_, cursor, _, err := loadState(path)
	if err != nil || cursor != 0 {
		t.Fatalf("cursor=%d err=%v", cursor, err)
	}
}

func TestLoadIgnoresTimeSinceSave(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	// Started 10s before the last save, and the save was an hour ago.
	os.WriteFile(path, []byte(`{"watches":[{"name":"a","elapsed_ns":2000000000,"running":true,
		"started_at":"2026-01-01T10:00:00Z"}],"saved_at":"2026-01-01T10:00:10Z"}`), 0o644)
	out, _, _, err := loadState(path)
	if err != nil {
		t.Fatal(err)
	}
	if out[0].running || out[0].elapsed != 12*time.Second {
		t.Fatalf("got %+v, want paused at 12s", out[0])
	}
}
