package bootstrap

import (
	"fmt"
	"strings"
	"time"

	_ "time/tzdata"

	"{{ .ProjectName }}/internal/config"
)

// DefaultTimezone is used when app.timezone is empty.
const DefaultTimezone = "UTC"

// App holds values produced by the ordered startup steps.
type App struct {
	Flag   *Flag
	Config *config.Config
}

type step struct {
	name string
	run  func(*App) error
}

// Bootstrap runs global startup steps in dependency order:
// parse flags, load configuration, then apply process-wide settings.
func Bootstrap() (*App, error) {
	app := &App{}
	steps := []step{
		{name: "parse flags", run: parseFlags},
		{name: "load configuration", run: loadConfiguration},
		{name: "set timezone", run: setTimezone},
	}

	for _, s := range steps {
		if err := s.run(app); err != nil {
			return nil, fmt.Errorf("%s: %w", s.name, err)
		}
	}
	return app, nil
}

func parseFlags(app *App) error {
	app.Flag = parseFlag()
	return nil
}

func loadConfiguration(app *App) error {
	cnf, err := config.NewConfig(app.Flag.Config)
	if err != nil {
		return err
	}
	app.Config = cnf
	return nil
}

func setTimezone(app *App) error {
	name := strings.TrimSpace(app.Config.App.Timezone)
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
