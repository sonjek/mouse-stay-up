package config

import (
	"fmt"
	"sync"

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

	Enabled              bool     `ini:"enabled"`
	WorkingHoursInterval string   `ini:"working-hours-interval"`
	WorkingHours         []string `ini:"working-hours,omitempty"`
}

func init() {
	// Create a folder to save the config file if it doesn't exist yet
	if err := config.CreateConfigFolder(appName); err != nil {
		fmt.Println(err)
	}

	// Calculate the configuration file path for saving when app parameters change
	configFilePath = config.GetConfigFilePath(appName, configFileName)
}

func NewConfig() *Config {
	// Define the default Config struct
	appConfig := &Config{
		Enabled:              true,
		WorkingHoursInterval: workingHours10_19,
		WorkingHours:         workingHours,
	}

	// Restores the configuration from disk if it exists
	isRestored := config.LoadFileToStruct(configFilePath, appConfig)

	// Saves the struct to an configuration file if it doesn't exist yet
	if !isRestored {
		saveConfig(appConfig)
	}

	return appConfig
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

func (c *Config) ToggleEnableDisable() {
	c.mu.Lock()
	c.Enabled = !c.Enabled
	c.mu.Unlock()

	saveConfig(c)
}

func (c *Config) SetWorkingHoursInterval(interval string) {
	c.mu.Lock()
	c.WorkingHoursInterval = interval
	c.mu.Unlock()

	saveConfig(c)
}

func saveConfig(appConfig *Config) {
	appConfig.mu.RLock()
	defer appConfig.mu.RUnlock()
	if err := config.SaveStructToFile(configFilePath, appConfig); err != nil {
		fmt.Println(err)
	}
}
