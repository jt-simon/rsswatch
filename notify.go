package main

import (
	"fmt"
	"log/slog"
	"net/http"
	"strings"
)

func notify(topic, message, priority, title string, tags []string) error {
	url := "https://ntfy.sh/" + topic

	req, err := http.NewRequest(http.MethodPost, url, strings.NewReader(message))
	if err != nil {
		return fmt.Errorf("creating notification: %w", err)
	}

	req.Header.Set("Title", title)
	req.Header.Set("Priority", priority)
	req.Header.Set("Tags", strings.Join(tags, ","))

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("sending notification: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("sending notification: %s", resp.Status)
	}

	slog.Info("sent notification to ntfy.sh", "topic", topic, "message", message, "priority", priority, "title", title)

	return nil
}
