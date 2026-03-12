package main

import (
	"gordle/game"
	"os"
)

func main() {
	corpus, err := game.ReadCorpus("words.txt")
	if err != nil {
		_, _ = os.Stderr.WriteString("Error reading corpus: " + err.Error() + "\n")
		os.Exit(1)
	}
	maxAttempts := 6
    g, err := game.New(os.Stdin, corpus, maxAttempts)
	if err != nil {
		_, _ = os.Stderr.WriteString("Error creating game: " + err.Error() + "\n")
		os.Exit(1)
	}

    g.Play()
}
