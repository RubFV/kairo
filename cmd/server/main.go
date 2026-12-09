package main

import (
	"context"
	"fmt"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/RubFV/kairo/internal/auth"
	"github.com/RubFV/kairo/internal/config"
	"github.com/RubFV/kairo/internal/db"
	"github.com/RubFV/kairo/internal/handler"
	"github.com/RubFV/kairo/internal/router"
	"github.com/RubFV/kairo/internal/service"
	"github.com/RubFV/kairo/internal/store"
	"github.com/RubFV/kairo/internal/tmpls"
	"github.com/RubFV/kairo/ui"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx); err != nil {
		slog.Error("error executing script", "error", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("failed to loading configuration: %w", err)
	}

	startupCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	pool, err := db.Start(startupCtx, cfg.DBUrl())
	if err != nil {
		return fmt.Errorf("failed to initialize database: %w", err)
	}
	defer func() {
		slog.Info("closing database connection")
		pool.Close()
	}()

	tmplsFs, err := fs.Sub(ui.Embed, "tmpls")
	if err != nil {
		return fmt.Errorf("error accesing tmpl FS: %w", err)
	}

	tmplCache, err := tmpls.LoadCache(tmplsFs)
	if err != nil {
		return fmt.Errorf("error loading tmpls: %w", err)
	}

	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	slog.SetDefault(logger)

	auth.InitStore(cfg.SessionKey)
	sessions := auth.SessionStore

	exercisesStore := store.NewExerciseStore(pool)
	levelsStore := store.NewLevelStore(pool)
	usersStore := store.NewUserStore(pool)

	exercisesService := service.NewExerciseService(exercisesStore, levelsStore, usersStore)
	levelsService := service.NewLevelService(levelsStore)
	usersService := service.NewUserService(usersStore)

	exercisesHandler := handler.NewExerciseHandler(exercisesService, tmplCache, logger)
	levelsHandler := handler.NewLevelHandler(levelsService, tmplCache, logger)
	usersHandler := handler.NewUserHandler(usersService, sessions, tmplCache, logger)

	routerServer := router.NewServer(usersHandler, levelsHandler, exercisesHandler)
	r := routerServer.Setup()

	address := ":" + cfg.Port
	slog.Info(fmt.Sprintf("kairo running on http://localhost%s", address))

	server := &http.Server{
		Addr:    address,
		Handler: r,
		BaseContext: func(l net.Listener) context.Context {
			return ctx
		},
	}

	serverErr := make(chan error, 1)

	go func() {
		serverErr <- server.ListenAndServe()
	}()

	select {
	case err := <-serverErr:
		if err != nil && err != http.ErrServerClosed {
			return fmt.Errorf("critic fail on http server: %w", err)
		}
		return nil

	case <-ctx.Done():
		slog.Info("shutdowing http server ...")

		shutdownCtx, cancelShutdownCtx := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancelShutdownCtx()

		if err := server.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("error shutdowing server: %w", err)
		}

		slog.Info("server shutdown correctly")
		return nil
	}
}
