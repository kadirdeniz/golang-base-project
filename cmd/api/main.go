package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	"github.com/gofiber/fiber/v3"

	"github.com/kadirdeniz/golang-base-project/internal/config"
)

var version = "dev"

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	app, cleanup, err := initializeAPI(ctx, cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer cleanup()

	addr := ":" + strconv.FormatUint(uint64(cfg.API.Port), 10)
	app.logger.Info(ctx, "API listening", "addr", addr, "version", version)
	if err := app.server.Listen(addr, fiber.ListenConfig{GracefulContext: ctx, DisableStartupMessage: true}); err != nil {
		app.logger.Fatal(ctx, "Serve the API", "error", err)
	}
	app.logger.Info(ctx, "API stopped")
}
