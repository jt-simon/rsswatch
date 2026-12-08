package main

import (
	"encoding/xml"
	"fmt"
	"log/slog"
	"net/http"
	"sync"
	"time"
)

type RSS struct {
	Items []Item `xml:"channel>item"`
}

type Item struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
}

type result struct {
	url   string
	items []Item
	err   error
}

var client = &http.Client{Timeout: 10 * time.Second}

func fetchAll(urls []string) []result {
	slog.Info("fetching all feeds")
	results := make([]result, len(urls))
	var wg sync.WaitGroup

	for i, url := range urls {
		wg.Go(func() {
			items, err := fetchFeed(url)
			results[i] = result{url, items, err}
		})
	}

	wg.Wait()
	slog.Info("finished fetching feeds")
	return results
}

func fetchFeed(url string) ([]Item, error) {
	slog.Info("attempting to fetch feed url", "url", url)
	resp, err := client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("fetching %s: %w", url, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fetching %s: %s", url, resp.Status)
	}

	var rss RSS
	if err := xml.NewDecoder(resp.Body).Decode(&rss); err != nil {
		return nil, fmt.Errorf("parsing %s: %w", url, err)
	}

	slog.Info("finished fetching feed url", "url", url)
	return rss.Items, nil
}
