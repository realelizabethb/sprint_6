package service

import (
	"errors"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

var ErrorsMessage = errors.New("nothing in str")

func ConverseStr(word string) (string, error) {
	noBackspace := strings.TrimSpace(word)
	if noBackspace == "" {
		return "", ErrorsMessage
	}
	if MorseWord(noBackspace) {
		result := morse.ToText(noBackspace)
		return result, nil
	}
	result := morse.ToMorse(noBackspace)
	return result, nil
}
func MorseWord(word string) bool {
	/*for _, a := range word {
		if a != '.' && a != '-' && a != '\n' && a != '\r' {
			return false
		}
	}
	return true*/
	if len(word) == 0 {
		return false
	}

	morseSymbols := 0
	allSymbols := 0

	for _, a := range word {
		if a == ' ' || a == '\n' || a == '\r' || a == '\t' {
			continue
		}
		allSymbols++

		if a == '.' || a == '-' {
			morseSymbols++
		}
	}
	if allSymbols == 0 {
		return false
	}
	return (float64(morseSymbols) / float64(allSymbols)) > 0.8
}
