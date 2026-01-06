package service

import (
	"errors"
	"fmt"
	"unicode"
)

var (
	// input validation errors
	ErrEmptyArgsList    = errors.New("argument list not provided")
	ErrArgsListExceeded = errors.New("argument list exceeded")

	// Ascii validation errors
	ErrNotASCII = errors.New("provided text is not ASCII or not visible")
)

// Checks given arguments
func InputValidation(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("error: %w", ErrEmptyArgsList)
	}

	if len(args) > 1 {
		return fmt.Errorf("error: %w\narguments received %d, required number of arguments 1", ErrArgsListExceeded, len(args))
	}

	return nil
}

// Validates input for ascii character
func IsASCII(s string) error {
	for _, r := range s {
		if 32 > r || r > unicode.MaxASCII {
			return fmt.Errorf("error: %w", ErrNotASCII)
		}
	}

	return nil
}
