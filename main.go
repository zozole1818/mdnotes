package main

import (
	"context"
	"errors"
	"github.com/zozole1818/mdnotes/internal/handlers"
	"github.com/zozole1818/mdnotes/internal/notes"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"
)

var (
	apiPrefix = "/api"
	uiPrefix  = "/ui"

	notesDir = "C:\\Users\\Zuzanna\\funspace\\chectsheet"
)

func main() {
	slog.SetLogLoggerLevel(slog.LevelDebug)
	ctx, cancel := context.WithCancel(context.Background())
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sigChan
		slog.Warn("Interrupt signal received. Shutting down...")
		cancel()
	}()

	if len(os.Args) > 1 {
		notesDir = os.Args[1]
		slog.Info("custom notes dir found", "dir", notesDir)
	}

	port := 8080
	server := &http.Server{
		Addr: ":" + strconv.Itoa(port),
	}

	mdNoter := notes.NewMdNoter(&notes.FileStorage{})
	dirReader := notes.NewDirReader(notesDir)

	noteHandler := handlers.NewNoteHandler(ctx, dirReader, mdNoter)
	uiHandler := handlers.NewUiHandler(ctx, dirReader, mdNoter)

	go func() {
		http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, uiPrefix+"/notes", http.StatusPermanentRedirect)
		})

		http.HandleFunc(apiPrefix+"/quotes", handlers.MethodWrapper(noteHandler.GetQuote(), http.MethodGet))

		http.HandleFunc(apiPrefix+"/notes", handlers.MethodWrapper(noteHandler.CreateNote(), http.MethodPost))
		http.HandleFunc(apiPrefix+"/notes/{name}", handlers.MethodWrapper(noteHandler.GetOrReplaceNote(), http.MethodGet, http.MethodPut))

		http.HandleFunc(uiPrefix+"/notes", handlers.MethodWrapper(uiHandler.Index(), http.MethodGet))

		slog.Info("Starting HTTP server :" + strconv.Itoa(port) + "...")
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("HTTP server ListenAndServe: " + err.Error())
		}
	}()

	// Wait for context cancellation
	<-ctx.Done()

	// Graceful shutdown
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer shutdownCancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		slog.Error("server shutdown error", "error", err)
	}

	<-shutdownCtx.Done()
	slog.Info("Server shutdown complete.")
}
