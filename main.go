package main

import (
	"context"
	"flag"
	"os"
	"path"
	"syscall"

	"github.com/rs/zerolog/log"

	"github.com/octetworks/smsc/internal/core"
	"github.com/octetworks/smsc/internal/process"

	_ "github.com/octetworks/smsc/internal/module/http"
	_ "github.com/octetworks/smsc/internal/module/json"
	_ "github.com/octetworks/smsc/internal/module/log"
	_ "github.com/octetworks/smsc/internal/module/postgres"
)

func main() {
	process.Run(func(ctx context.Context, sigManager *process.SignalManager) process.ExitCode {
		config := flag.String("c", "config/main.ptc", "path to Particle configuration")
		flag.Parse()

		configDir := os.DirFS(path.Dir(*config))
		configEntrypoint := path.Base(*config)

		app := core.New(configDir, configEntrypoint)
		defer app.Shutdown()

		if err := app.Load(ctx); err != nil {
			log.Error().Err(err).Msg("failed to load core")
			return process.ExitConfig
		}

		if err := app.Configure(); err != nil {
			log.Error().Err(err).Msg("core configuration failed")
			return process.ExitConfig
		}

		sigManager.On(syscall.SIGHUP, app.Reload)

		log.Info().Msg("loaded core")

		if err := app.Run(ctx); err != nil {
			log.Error().Err(err).Msg("app run terminated")
			return process.ExitSoftware
		}

		return process.ExitOK
	})
}
