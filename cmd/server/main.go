package main

import (
	"errors"
	"log"
	"os"

	"01.tomorrow-school.ai/git/bsagidan/ascii-art.git/internal/app"
	"01.tomorrow-school.ai/git/bsagidan/ascii-art.git/internal/validation"
)

func main() {
	log.SetFlags(0)

	args := os.Args[1:]

	err := app.Run(args)
	if err != nil {
		if errors.Is(err, validation.ErrEmptyArgsList) || errors.Is(err, validation.ErrArgsListExceeded) {
			log.Fatalf("%v\nusage: go run /cmd/main.go \"Text\"", err)
		}

		log.Fatal(err)
	}
}
