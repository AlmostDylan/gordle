package game

type corpusError string

type gameError string

func (e corpusError) Error() string {
	return string(e)
}

func (e gameError) Error() string {
	return string(e)
}

const ErrCorpusIsEmpty = corpusError("Corpus is empty, cannot select a random word.")

var ErrInvalidWordLength = gameError("Invalid guess, word does not have the same number of characters as the solution.")
