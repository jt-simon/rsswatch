package main

import (
	"fmt"
	"regexp"
	"strings"
)

func matches(rule Rule, item Item) bool {
	if len(rule.All) == 0 && len(rule.Any) == 0 {
		fmt.Printf("The rule %s did not have at least one matching criteria.\n", rule.Name)
		return false
	}

	checkText := item.Title + " " + item.Description

	if len(strings.TrimSpace(checkText)) == 0 {
		fmt.Printf("The item's (ID %s) title and summary were empty.\n", item.Link)
		return false
	}

	// The item cannot contain any `Exclude` word
	for _, value := range rule.Exclude {
		if containsWord(checkText, value) {
			return false
		}
	}

	// The item must contain every `All` word
	for _, value := range rule.All {
		if !containsWord(checkText, value) {
			return false
		}
	}

	// The item must contain at least one `Any` word
	if len(rule.Any) > 0 {
		foundOne := false
		for _, value := range rule.Any {
			if containsWord(checkText, value) {
				foundOne = true
			}
		}

		if !foundOne {
			return false
		}
	}

	// If we made it here, it should be a match
	return true
}

func containsWord(text, term string) bool {
	pattern := `(?i)\b` + regexp.QuoteMeta(term) + `\b`

	match, err := regexp.MatchString(pattern, text)
	if err != nil {
		fmt.Println("An error occurred when trying to match the string.")
		return false
	}

	return match
}
