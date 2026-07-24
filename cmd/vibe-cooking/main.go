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
	if err := run(os.Args[1:]...); err != nil {
		slog.Error("vibe cooking stopped", "error", err)
		os.Exit(1)
	}
}

func run(args ...string) error {
	if len(args) > 0 {
		if len(args) != 2 || args[0] != "backup" {
			return errors.New("usage: vibe-cooking backup <destination.zip>")
		}
		return writeBackup(envOrDefault("DATA_DIR", "./data"), args[1])
	}
	address := envOrDefault("LISTEN_ADDRESS", ":8080")
	dataDir := envOrDefault("DATA_DIR", "./data")
	actionToken := strings.TrimSpace(os.Getenv("ACTION_API_TOKEN"))
	if actionToken != "" && len(actionToken) < 32 {
		return errors.New("ACTION_API_TOKEN must contain at least 32 characters")
	}
	publicBaseURL, err := parsePublicBaseURL(os.Getenv("PUBLIC_BASE_URL"))
	if err != nil {
		return err
	}
	if actionToken != "" && publicBaseURL == "" {
		return errors.New("PUBLIC_BASE_URL must be set when actions are enabled")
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

func parsePublicBaseURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", nil
	}
	parsed, err := url.Parse(raw)
	if err != nil || !parsed.IsAbs() || parsed.Host == "" || parsed.User != nil || parsed.RawQuery != "" || parsed.ForceQuery || parsed.Fragment != "" || parsed.RawFragment != "" || parsed.Opaque != "" || parsed.Path != "" && parsed.Path != "/" {
		return "", errors.New("PUBLIC_BASE_URL must be an HTTPS origin without a path, query, fragment, or credentials")
	}
	host := strings.ToLower(strings.TrimSuffix(parsed.Hostname(), "."))
	if host == "" || strings.HasSuffix(parsed.Host, ":") {
		return "", errors.New("PUBLIC_BASE_URL must contain a valid host")
	}
	isLocal := host == "localhost" || host == "127.0.0.1" || host == "::1"
	if parsed.Scheme != "https" && !(parsed.Scheme == "http" && isLocal) {
		return "", errors.New("PUBLIC_BASE_URL must use HTTPS (HTTP is allowed only for loopback development)")
	}
	return parsed.Scheme + "://" + parsed.Host, nil
}

func envOrDefault(name, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(name)); value != "" {
		return value
	}
	return fallback
}
