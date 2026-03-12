package game

import (
	"os"
	"fmt"
	"strings"
	"math/rand"
)

func ReadCorpus(path string) ([]string, error) {
	file, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("Error reading corpus file: %w", err)
	}
	if len(file) == 0 {
		return nil, ErrCorpusIsEmpty
	}

	words := strings.Fields(string(file))

	return words, nil
}

func pickWord(corpus []string) string {
	index := rand.Intn(len(corpus))

	return corpus[index]
}
