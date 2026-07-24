package main

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/burakemirsezen/vibe-cooking/internal/app"
)

func main() {
	if err := run(); err != nil {
		slog.Error("server stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	address := envOrDefault("LISTEN_ADDRESS", ":8080")
	dataDir := envOrDefault("DATA_DIR", "./data")
	actionToken := strings.TrimSpace(os.Getenv("ACTION_API_TOKEN"))
	if actionToken != "" && len(actionToken) < 32 {
		return errors.New("ACTION_API_TOKEN must contain at least 32 characters")
	}
	publicBaseURL := strings.TrimRight(strings.TrimSpace(os.Getenv("PUBLIC_BASE_URL")), "/")
	if actionToken != "" {
		parsed, err := url.Parse(publicBaseURL)
		isLocal := parsed.Hostname() == "localhost" || parsed.Hostname() == "127.0.0.1"
		if err != nil || parsed.Host == "" || parsed.Scheme != "https" && !(isLocal && parsed.Scheme == "http") {
			return errors.New("PUBLIC_BASE_URL must be an absolute HTTPS URL when actions are enabled")
		}
	}

	handler := app.NewServer(app.NewFileStore(dataDir), actionToken, nil)
	handler.SetPublicBaseURL(publicBaseURL)
	server := &http.Server{
		Addr:              address,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	slog.Info("starting Vibe Cooking", "address", address, "dataDir", dataDir, "actionsEnabled", actionToken != "")
	if err := server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("serve HTTP: %w", err)
	}
	return nil
}

func envOrDefault(name, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(name)); value != "" {
		return value
	}
	return fallback
}
