package config

import (
	"errors"
	"fmt"
	"os"
	"sync"

	"github.com/sonjek/mouse-stay-up/internal/timewindow"
	"github.com/sonjek/mouse-stay-up/pkg/config"
)

const (
	GitRepo        string = "https://github.com/sonjek/mouse-stay-up"
	appName        string = "mouse-stay-up"
	configFileName string = "config.conf"

	workingHours00_00 = "00:00-00:00"
	workingHours08_18 = "08:00-18:00"
	workingHours09_19 = "09:00-19:00"
	workingHours10_19 = "10:00-19:00"
	workingHours10_20 = "10:00-20:00"
)

var (
	configFilePath string

	// workingHours is the selectable working-hours intervals, defined in code (not persisted).
	workingHours = []string{
		workingHours08_18,
		workingHours09_19,
		workingHours10_19,
		workingHours10_20,
		workingHours00_00,
	}
)

type Config struct {
	mu sync.RWMutex

	Enabled              bool   `ini:"enabled"`
	WorkingHoursInterval string `ini:"working-hours-interval"`
}

// NewConfig loads the config from disk, or creates and saves a default one.
func NewConfig() (*Config, error) {
	if err := config.CreateConfigFolder(appName); err != nil {
		return nil, err
	}

	path, err := config.GetConfigFilePath(appName, configFileName)
	if err != nil {
		return nil, err
	}
	configFilePath = path

	appConfig := &Config{
		Enabled:              true,
		WorkingHoursInterval: workingHours10_19,
	}

	// Only a missing file is replaced with defaults; any other error keeps
	// the user's file intact.
	err = config.LoadFileToStruct(configFilePath, appConfig)
	switch {
	case errors.Is(err, os.ErrNotExist):
		if err := saveConfig(appConfig); err != nil {
			return nil, err
		}
	case err != nil:
		return nil, fmt.Errorf("%s: %w", configFilePath, err)
	default:
		// err == nil: config loaded successfully
	}

	// Validate once at startup, not on every iteration.
	if err := timewindow.ValidateTimeWindow(appConfig.WorkingHoursInterval); err != nil {
		return nil, fmt.Errorf("invalid working-hours interval: %w", err)
	}

	return appConfig, nil
}

// IsEnabled reports whether mouse movement is enabled.
func (c *Config) IsEnabled() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.Enabled
}

// GetWorkingHoursInterval returns the currently selected working-hours interval.
func (c *Config) GetWorkingHoursInterval() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.WorkingHoursInterval
}

// GetWorkingHours returns the selectable working-hours intervals.
func (c *Config) GetWorkingHours() []string {
	return append([]string(nil), workingHours...)
}

func (c *Config) ToggleEnableDisable() error {
	c.mu.Lock()
	c.Enabled = !c.Enabled
	c.mu.Unlock()

	return saveConfig(c)
}

func (c *Config) SetWorkingHoursInterval(interval string) error {
	c.mu.Lock()
	c.WorkingHoursInterval = interval
	c.mu.Unlock()

	return saveConfig(c)
}

func saveConfig(appConfig *Config) error {
	appConfig.mu.RLock()
	defer appConfig.mu.RUnlock()
	if err := config.SaveStructToFile(configFilePath, appConfig); err != nil {
		return fmt.Errorf("error saving config: %w", err)
	}
	return nil
}
