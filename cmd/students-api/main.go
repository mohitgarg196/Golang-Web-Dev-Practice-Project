package main

import (
	"context"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/codersgyan/students-api/internal/config"
	"github.com/codersgyan/students-api/internal/http/handlers/student"
	"github.com/codersgyan/students-api/internal/storage/sqlite"
)

func main() {
	// load config
	cfg := config.MustLoad()	// config loaded
	// database setup

	storage, err := sqlite.New(cfg)
	if err != nil {
		log.Fatal(err)		// log.fatal immediately terminates the function
	}

	slog.Info("storage initialized", slog.String("env", cfg.Env), slog.String("version", "1.0.0"))

	// setup router
	router := http.NewServeMux()	// router has been setup

	router.HandleFunc("POST /api/students", student.New(storage))	// handling routes
	router.HandleFunc("GET /api/students/{id}", student.GetById(storage))
	router.HandleFunc("GET /api/students", student.GetList(storage))
	// setup server

	server := http.Server{		// server setup on defined port
		Addr:    cfg.Addr,
		Handler: router,
	}

	slog.Info("server started", slog.String("address", cfg.Addr))

	done := make(chan os.Signal, 1)		// we started a goroutine to listen for signals

	signal.Notify(done, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)	// it will be notified when interruption signal is received

	go func() {
		err := server.ListenAndServe()		// started listening on defined port
		if err != nil {
			log.Fatal("failed to start server")
		}
	}()

	<-done	// waiting till done channel is closed

	slog.Info("shutting down the server")

	// while shutting down the server, we will wait for 5 seconds if taking more than that, will be logged
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		slog.Error("failed to shutdown server", slog.String("error", err.Error()))
	}

	slog.Info("server shutdown successfully")

}