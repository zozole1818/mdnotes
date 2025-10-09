package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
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

	//notesDir = "C:\\Users\\Zuzanna\\funspace\\chectsheet"
)

func main() {
	slog.SetLogLoggerLevel(slog.LevelDebug)

	// Define flags with default values
	port := flag.Int("p", 8080, "port to run the server on")
	notesDir := flag.String("dir", "C:\\Users\\Zuzanna\\funspace\\chectsheet", "path to the notes directory")

	// Parse the flags
	flag.Parse()

	// Print help if -h or --help is provided
	flag.Usage = func() {
		_, _ = fmt.Fprintf(flag.CommandLine.Output(), "Usage of %s:\n", os.Args[0])
		_, _ = fmt.Fprintf(flag.CommandLine.Output(), "A simple markdown notes web application with a clean interface for viewing and managing your markdown notes.")
		flag.PrintDefaults()
	}

	ctx, cancel := context.WithCancel(context.Background())
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sigChan
		slog.Warn("Interrupt signal received. Shutting down...")
		cancel()
	}()

	server := &http.Server{
		Addr: ":" + strconv.Itoa(*port),
	}

	mdNoter := notes.NewMdNoter(&notes.FileStorage{})
	dirReader := notes.NewDirReader(*notesDir)

	noteHandler := handlers.NewNoteHandler(ctx, dirReader, mdNoter)
	uiHandler := handlers.NewUiHandler(ctx, dirReader, mdNoter)

	// Create a file server for static files
	fs := http.FileServer(http.Dir("./static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	go func() {
		http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, uiPrefix+"/notes", http.StatusPermanentRedirect)
		})

		http.HandleFunc(apiPrefix+"/quotes", handlers.MethodWrapper(noteHandler.GetQuote(), http.MethodGet))

		http.HandleFunc(apiPrefix+"/notes", handlers.MethodWrapper(noteHandler.CreateNote(), http.MethodPost))
		http.HandleFunc(apiPrefix+"/notes/{name}", handlers.MethodWrapper(noteHandler.GetOrReplaceNote(), http.MethodGet, http.MethodPut))

		http.HandleFunc(uiPrefix+"/notes", handlers.MethodWrapper(uiHandler.Index(), http.MethodGet))

		slog.Info("Starting HTTP server :" + strconv.Itoa(*port) + "...")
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
