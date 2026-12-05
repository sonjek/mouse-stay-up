package config

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

type testConfig struct {
	Enabled              bool   `ini:"enabled"`
	WorkingHoursInterval string `ini:"working-hours-interval"`
}

func TestSaveAndLoadRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.conf")

	want := &testConfig{Enabled: true, WorkingHoursInterval: "10:00-19:00"}
	if err := SaveStructToFile(path, want); err != nil {
		t.Fatalf("SaveStructToFile: %v", err)
	}

	// No temp files should be left behind.
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}
	if len(entries) != 1 || entries[0].Name() != "config.conf" {
		t.Fatalf("expected only config.conf, got %v", entries)
	}

	// Permissions should be 0600.
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("Stat: %v", err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Errorf("file permissions = %o, want 600", info.Mode().Perm())
	}

	var got testConfig
	if err := LoadFileToStruct(path, &got); err != nil {
		t.Fatalf("LoadFileToStruct: %v", err)
	}
	if got != *want {
		t.Errorf("round trip = %+v, want %+v", got, *want)
	}
}

func TestSaveStructToFileEmptyPath(t *testing.T) {
	if err := SaveStructToFile("", &testConfig{}); err == nil {
		t.Error("expected error for empty path, got nil")
	}
}

func TestSaveStructToFileMissingDir(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing", "config.conf")
	if err := SaveStructToFile(path, &testConfig{}); err == nil {
		t.Error("expected error for missing directory, got nil")
	}
}

func TestLoadFileToStructEmptyPath(t *testing.T) {
	var got testConfig
	if err := LoadFileToStruct("", &got); err == nil {
		t.Error("expected error for empty path, got nil")
	}
}

func TestLoadFileToStructMissingFile(t *testing.T) {
	var got testConfig
	err := LoadFileToStruct(filepath.Join(t.TempDir(), "nope.conf"), &got)
	if !errors.Is(err, os.ErrNotExist) {
		t.Errorf("expected os.ErrNotExist for missing file, got %v", err)
	}
}

func TestLoadFileToStructUnparsableFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.conf")
	if err := os.WriteFile(path, []byte("no delimiter here\n"), 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	var got testConfig
	err := LoadFileToStruct(path, &got)
	if err == nil || errors.Is(err, os.ErrNotExist) {
		t.Errorf("expected parse error, got %v", err)
	}
}

func TestSaveStructToFileOverwritesAtomically(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.conf")

	first := &testConfig{Enabled: true, WorkingHoursInterval: "08:00-18:00"}
	if err := SaveStructToFile(path, first); err != nil {
		t.Fatalf("first save: %v", err)
	}

	second := &testConfig{Enabled: false, WorkingHoursInterval: "00:00-00:00"}
	if err := SaveStructToFile(path, second); err != nil {
		t.Fatalf("second save: %v", err)
	}

	var got testConfig
	if err := LoadFileToStruct(path, &got); err != nil {
		t.Fatalf("LoadFileToStruct: %v", err)
	}
	if got != *second {
		t.Errorf("round trip after overwrite = %+v, want %+v", got, *second)
	}
}

func TestLoadFileToStructIgnoresStaleWorkingHoursKey(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.conf")

	// A config written by an older version still carries the working-hours key.
	stale := "[DEFAULT]\nenabled = true\n" +
		"working-hours-interval = 09:00-19:00\n" +
		"working-hours = 08:00-18:00,09:00-19:00\n"
	if err := os.WriteFile(path, []byte(stale), 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	var got testConfig
	if err := LoadFileToStruct(path, &got); err != nil {
		t.Fatalf("LoadFileToStruct: %v", err)
	}
	if !got.Enabled || got.WorkingHoursInterval != "09:00-19:00" {
		t.Errorf("loaded = %+v, want enabled=true interval=09:00-19:00", got)
	}
}
