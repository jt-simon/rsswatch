package main

import "testing"

func TestMatches(t *testing.T) {
	rule := Rule{
		Name:    "iPhone 30 Released",
		All:     []string{"iPhone", "30"},
		Any:     []string{"released", "now available"},
		Exclude: []string{"rumored"},
	}

	tests := []struct {
		name  string
		title string
		want  bool
	}{
		{"basic match", "iPhone 30 released today", true},
		{"ignores case", "IPHONE 30 NOW AVAILABLE", true},
		{"missing an all term", "iPhone released today", false},
		{"missing any term", "iPhone 30 announced", false},
		{"excluded term", "iPhone 30 rumored to be released", false},
		{"whole words only", "iPhone 300 released", false},
		{"", "", false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := matches(rule, Item{Title: tc.title})
			if got != tc.want {
				t.Errorf("matches(%q) = %v, want %v", tc.title, got, tc.want)
			}
		})
	}
}
