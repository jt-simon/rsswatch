package main

import (
	"encoding/xml"
	"fmt"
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
	results := make([]result, len(urls))
	var wg sync.WaitGroup

	for i, url := range urls {
		wg.Go(func() {
			items, err := fetchFeed(url)
			results[i] = result{url, items, err}
		})
	}

	wg.Wait()
	return results
}

func fetchFeed(url string) ([]Item, error) {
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

	return rss.Items, nil
}
