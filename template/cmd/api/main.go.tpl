package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "time/tzdata"

	"{{ .ProjectName }}/internal/config"
)

func main() {
	app, cleanup, err := initAPIServer()
	if err != nil {
		panic(fmt.Sprintf("failed to init app: %v", err))
	}
	defer cleanup()
	defer app.Logger.Close()

	if err := config.ApplyTimezone(app.Config.App.Timezone); err != nil {
		panic(fmt.Sprintf("failed to set timezone: %v", err))
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	srv := http.Server{
		Addr:         fmt.Sprintf("%s:%d", app.Config.App.Host, app.Config.App.Port),
		Handler:      app.Server.Handler,
		ReadTimeout:  time.Second * 5,
		WriteTimeout: time.Second * 5,
	}

	go func() {
		app.Logger.Infof(ctx, "server listening on %s", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			app.Logger.Errorf(ctx, "listen: %s", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	// kill (no param) default send syscall.SIGTERM
	// kill -2 is syscall.SIGINT
	// kill -9 is syscall.SIGKILL but can't be caught, so don't need add it
	signal.Notify(
		quit,
		syscall.SIGINT, syscall.SIGTERM, syscall.SIGUSR1, syscall.SIGUSR2,
	)
	{{ "<" | Safe }}-quit
	app.Logger.Info(ctx, "Shutdown Server ...")

	timeoutCtx, timeoutCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer timeoutCancel()
	if err := srv.Shutdown(timeoutCtx); err != nil {
		app.Logger.Errorf(ctx, "Server Shutdown: %s", err)
	}

	app.Logger.Info(ctx, "Server exiting")
}
