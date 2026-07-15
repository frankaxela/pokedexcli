package main

import "strings"

func cleanInput(text string) []string {
	var cleaned []string

	words := strings.Split(text, " ")
	for _, word := range words {
		if word != "" {
			cleaned = append(cleaned, strings.ToLower(word))
		}
	}

	return cleaned
}
