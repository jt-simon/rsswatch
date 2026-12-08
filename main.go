package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
)

type Settings struct {
	Feeds     []string `json:"feeds"`
	Rules     []Rule   `json:"rules"`
	NtfyTopic string   `json:"ntfyTopic"`
	NtfyTitle string   `json:"ntfyTitle"`
}

type Rule struct {
	Name    string   `json:"name"`
	All     []string `json:"all"`
	Any     []string `json:"any"`
	Exclude []string `json:"exclude"`
}

func loadSettings(path string) (Settings, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Settings{}, fmt.Errorf("reading settings: %w", err)
	}

	var settings Settings
	if err := json.Unmarshal(data, &settings); err != nil {
		return Settings{}, fmt.Errorf("parsing %s: %w", path, err)
	}

	return settings, nil
}

func getExeDir() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}

	exe, err = filepath.EvalSymlinks(exe)
	if err != nil {
		return "", err
	}

	return filepath.Dir(exe), nil
}

func setupLogger(path string, level slog.Level) error {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return fmt.Errorf("opening log file: %w", err)
	}

	w := io.MultiWriter(os.Stderr, file)
	slog.SetDefault(slog.New(slog.NewJSONHandler(w, &slog.HandlerOptions{Level: level})))
	return nil
}

func main() {
	var level slog.Level
	if err := level.UnmarshalText([]byte(os.Getenv("LOG_LEVEL"))); err != nil {
		level = slog.LevelInfo
	}

	exeDir, err := getExeDir()
	if err != nil {
		slog.Error("finding executable directory", "error", err)
		os.Exit(1)
	}

	logDir := filepath.Join(exeDir, "logs")

	if err := os.MkdirAll(logDir, 0o755); err != nil {
		slog.Error("creating log file directory", "error", err)
		os.Exit(1)
	}

	if err := setupLogger(filepath.Join(logDir, "rsswatch.log"), level); err != nil {
		slog.Error("setting up logging", "error", err)
		os.Exit(1)
	}

	slog.Info("application started")

	settings, err := loadSettings(filepath.Join(exeDir, "settings.json"))
	if err != nil {
		slog.Error("loading settings", "error", err)
		os.Exit(1)
	}

	slog.Info("settings loaded", "feeds", len(settings.Feeds), "rules", len(settings.Rules))

	matchFound := false

	for _, r := range fetchAll(settings.Feeds) {
		if r.err != nil {
			slog.Error("fetching feed", "error", r.err)
			continue
		}

		for _, item := range r.items {
			for _, rule := range settings.Rules {
				if matches(rule, item) {
					matchFound = true
					slog.Info("item matched", "rule", rule.Name, "title", item.Title, "link", item.Link)
				}
			}
		}
	}

	if !matchFound {
		slog.Info("no matches found")
		return
	}

	slog.Info("at least one match was found.")

	if err := notify(settings.NtfyTopic, "A match was found.", "max", settings.NtfyTitle, []string{"rotating_light"}); err != nil {
		slog.Error("sending notification", "error", err)
		os.Exit(1)
	}

	slog.Info("notification sent")
}
