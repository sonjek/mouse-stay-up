package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/adrg/xdg"
)

// useTempConfigHome points the XDG config home at a temp dir for the test.
func useTempConfigHome(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	xdg.Reload()
	t.Cleanup(xdg.Reload)
	return filepath.Join(dir, appName, configFileName)
}

func TestNewConfigCreatesDefaultWhenMissing(t *testing.T) {
	path := useTempConfigHome(t)

	conf, err := NewConfig()
	if err != nil {
		t.Fatalf("NewConfig: %v", err)
	}
	if !conf.IsEnabled() || conf.GetWorkingHoursInterval() != workingHours10_19 {
		t.Errorf("defaults = enabled:%v interval:%q", conf.IsEnabled(), conf.GetWorkingHoursInterval())
	}
	if _, err := os.Stat(path); err != nil {
		t.Errorf("default config not saved: %v", err)
	}
}

func TestNewConfigKeepsUnparsableFile(t *testing.T) {
	path := useTempConfigHome(t)
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}
	broken := []byte("enabled = false\nthis line has no delimiter\n")
	if err := os.WriteFile(path, broken, 0o600); err != nil {
		t.Fatal(err)
	}

	if _, err := NewConfig(); err == nil {
		t.Fatal("NewConfig: expected error for unparsable config, got nil")
	}

	// #nosec G304 -- path is a test-controlled temp dir
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(broken) {
		t.Errorf("config file was overwritten:\n%s", got)
	}
}
