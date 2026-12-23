package config

import (
	"fmt"
	"os"
	"strings"
	"time"

	_ "time/tzdata"

	"github.com/google/wire"
	"gopkg.in/yaml.v3"

	"{{ .ProjectName }}/internal/bootstrap"
)

// DefaultTimezone is used when app.timezone is empty.
const DefaultTimezone = "Asia/Shanghai"

// NewConfig creates a new Config by reading from a yaml file.
// It is a wire provider that encapsulates flag parsing and file reading.
func NewConfig() (*Config, error) {
	// Get config file path from command-line flag
	flag := bootstrap.ParseFlag()

	// Read config file
	data, err := os.ReadFile(flag.Config)
	if err != nil {
		return nil, err
	}

	// Unmarshal yaml
	var cnf Config
	if err := yaml.Unmarshal(data, &cnf); err != nil {
		return nil, err
	}

	if err := ApplyTimezone(cnf.App.Timezone); err != nil {
		return nil, err
	}

	return &cnf, nil
}

// ApplyTimezone sets time.Local from an IANA timezone name.
// An empty value uses DefaultTimezone. An invalid name returns an error.
func ApplyTimezone(name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		name = DefaultTimezone
	}

	loc, err := time.LoadLocation(name)
	if err != nil {
		return fmt.Errorf("failed to load location %s: %w", name, err)
	}
	time.Local = loc
	return nil
}

var ProviderSetConfig = wire.NewSet(NewConfig)
