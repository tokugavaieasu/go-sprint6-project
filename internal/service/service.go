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
	lines := strings.Split(s, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		for _, r := range line {
			if !isValidMorseRune(r) {
				return false
			}
		}
		hasMorseSymbol := false
		for _, r := range line {
			if r == '.' || r == '-' {
				hasMorseSymbol = true
				break
			}
		}
		if !hasMorseSymbol {
			return false
		}
	}
	return true
}

func isValidMorseRune(r rune) bool {
	return r == '.' || r == '-' || r == ' ' || r == '\t'
}

func containsRussianLetters(s string) bool {
	for _, r := range s {
		if unicode.Is(unicode.Cyrillic, r) {
			return true
		}
	}
	return false
}