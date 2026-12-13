package config

import (
	"fmt"
)

// Validate fills empty fields from the defaults and refuses a newer version.
func (c *Config) Validate() error {
	defaults, err := Default()
	if err != nil {
		return err
	}

	if c.Version == 0 {
		c.Version = defaults.Version
	}
	if c.Version > Version {
		return fmt.Errorf("config version %d is newer than this build understands (%d)", c.Version, Version)
	}

	return nil
}
