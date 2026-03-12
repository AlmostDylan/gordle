package game

import (
	"testing"
	"errors"
)

func TestReadCorpus(t *testing.T) {
    tt := map[string]struct {
        file   string
        length int
        err    error
    }{
        "English corpus": {
            file:   "../words.txt",
            length: 50,
            err:    nil,
        },
    }

    for name, tc := range tt {
        t.Run(name, func(t *testing.T) {
            words, err := ReadCorpus(tc.file)
            if !errors.Is(tc.err, err) {
                t.Errorf("expected err %v, got %v", tc.err, err)
            }

            if tc.length != len(words) {
                t.Errorf("expected %d, got %d", tc.length, len(words))
            }
        })
    }
}

func TestPickWord(t *testing.T) {
    corpus := []string{"HELLO", "SALUT"}
    word := pickWord(corpus)

    if !inCorpus(corpus, word) {
        t.Errorf("expected a word in the corpus, got %q", word)
    }
}

func inCorpus(corpus []string, word string) bool {
    for _, corpusWord := range corpus {
        if corpusWord == word {
            return true
        }
    }
    return false
}
