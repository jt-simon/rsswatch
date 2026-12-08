package main

import (
	"encoding/json"
	"fmt"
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

func main() {
	exeDir, err := getExeDir()
	if err != nil {
		fmt.Fprintln(os.Stderr, "error finding executable directory: %w", err)
		os.Exit(1)
	}

	settings, err := loadSettings(filepath.Join(exeDir, "settings.json"))
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}

	fmt.Printf("Loaded %d feed(s) and %d rule(s)\n", len(settings.Feeds), len(settings.Rules))

	matchFound := false

	for _, r := range fetchAll(settings.Feeds) {
		if r.err != nil {
			fmt.Fprintln(os.Stderr, "error:", r.err)
			continue
		}

		for _, item := range r.items {
			for _, rule := range settings.Rules {
				if matches(rule, item) {
					matchFound = true
					//fmt.Printf(" [%s] %s\n    %s\n", rule.Name, item.Title, item.Link)
				}
			}
		}
	}

	if matchFound {
		fmt.Println("A match was found.")

		if err := notify(settings.NtfyTopic, "A match was found.", "max", settings.NtfyTitle, []string{"rotating_light"}); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
	} else {
		fmt.Println("No matches found.")
	}
}
