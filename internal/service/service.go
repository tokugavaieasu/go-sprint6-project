package service

import (
	"strings"
	"unicode"
	"go-sprint6-project/pkg/morse"
)

func AutoDetectAndConvert(input string) (string, error) {
	if input == "" {
		return "", nil
	}
	if isMorseCode(input) {
		return morse.ToText(input), nil
	}
	return morse.ToMorse(input), nil
}

func isMorseCode(s string) bool {
	s = strings.TrimSpace(s)
	if s == "" {
		return false
	}
	if containsRussianLetters(s) {
		return false
	}
	if containsLatinLetters(s) {
		return false
	}
	words := strings.Fields(s)
	for _, word := range words {
		for _, r := range word {
			if r != '.' && r != '-' {
				return false
			}
		}
	}
	return true
}

func containsRussianLetters(s string) bool {
	for _, r := range s {
		if unicode.Is(unicode.Cyrillic, r) {
			return true
		}
	}
	return false
}

func containsLatinLetters(s string) bool {
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') {
			return true
		}
	}
	return false
}