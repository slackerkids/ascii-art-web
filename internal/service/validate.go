package service

import (
	"errors"
	"fmt"
	"unicode"
)

var (
	// Ascii validation errors
	ErrNotASCII = errors.New("provided text is not ASCII or not visible")
)

// Validates input for ascii character
func IsASCII(s string) error {
	for _, r := range s {
		if (32 > r || r > unicode.MaxASCII) && r != '\n' {
			return fmt.Errorf("error: %w", ErrNotASCII)
		}
	}

	return nil
}
