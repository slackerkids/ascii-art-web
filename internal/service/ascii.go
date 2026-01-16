package service

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"
)

const (
	maxAsciiChar    = 127
	asciiSpace      = 32
	asciiCharHeight = 8

	assetsPath = "assets/"
	extension  = ".txt"
)

var (
	ErrIncorrectFormat     = errors.New("incorrect format")
	ErrCharNotLoaded       = errors.New("character not loaded into font body")
	ErrFileNotProvided     = errors.New("provided file is nil")
	ErrFontNameNotProvided = errors.New("provided font name is empty")
)

type Font struct {
	fontName string
	body     [][]string
}

// var fonts = map[string]Font{}

// func InitFonts()

func NewFont(fontName string) (*Font, error) {
	if fontName == "" {
		return nil, fmt.Errorf("checking font name: %w", ErrFontNameNotProvided)
	}

	fontName = fontName + extension
	file, err := os.Open(assetsPath + fontName)
	if err != nil {
		return nil, fmt.Errorf("ascii banner load: %w", ErrFileNotProvided)
	}
	defer file.Close()

	allowedAsciiChars := maxAsciiChar - asciiSpace
	font := make([][]string, allowedAsciiChars)

	scanner := bufio.NewScanner(file)
	for i := range allowedAsciiChars {
		scanner.Scan()
		for range asciiCharHeight {
			ok := scanner.Scan()
			if !ok {
				return nil, fmt.Errorf("reading file %w", ErrIncorrectFormat)
			}

			font[i] = append(font[i], scanner.Text())
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scanning file: %w", err)
	}

	f := &Font{
		fontName: fontName,
		body:     font,
	}
	return f, nil
}

func (f Font) GetChar(r rune) []string {
	if r < asciiSpace || r >= maxAsciiChar {
		return nil
	}
	index := int(r - asciiSpace)

	return f.body[index]
}

// AsciiString return print ready ascii string
func (f Font) AsciiString(text string) (string, error) {
	if text == "" {
		return "", nil
	}

	var builder strings.Builder

	text = strings.ReplaceAll(text, "\\n", "\n")
	textSlice := SplitByNewline(text)

	for _, line := range textSlice {
		if line == "" {
			builder.WriteRune('\n')
			continue
		}

		for i := range asciiCharHeight {
			for _, r := range line {
				char := f.GetChar(r)
				if char == nil {
					return "", fmt.Errorf("getting character: %w", ErrCharNotLoaded)
				}
				line := char[i]

				builder.WriteString(line)
			}
			builder.WriteRune('\n')
		}
	}

	return builder.String(), nil
}

// SplitByNewline splits a string by newline characters.
func SplitByNewline(s string) []string {
	lines := strings.Split(s, "\n")

	containsOnlyNewlines := strings.Trim(s, "\n") == ""
	endsWithEmptyString := len(lines) > 0 && lines[len(lines)-1] == ""

	// "\n\n" produces ["", "", ""] after Split, trim the extra empty string.
	if containsOnlyNewlines && endsWithEmptyString {
		return lines[:len(lines)-1]
	}

	return lines
}

func (f Font) Print(text string) {
	if text == "" {
		return
	}

	fmt.Print(text)
}
