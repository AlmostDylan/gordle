package game

import (
	"bufio"
	"fmt"
	"io"
	"strings"
	"os"
	"slices"
)

// Game represents a Gordle game instance
type Game struct{
	reader *bufio.Reader
	solution []rune
	maxAttempts int
	attempts [][]rune
	feedbacks []feedback
}

// New creates a new Game instance
func New(playerInput io.Reader, corpus []string, maxAttempts int) (*Game, error) {
	if len(corpus) == 0 {
		return nil, ErrCorpusIsEmpty
	}

	g := &Game{
		reader: bufio.NewReader(playerInput),
		solution: splitToUppercaseCharacters(pickWord(corpus)),
		maxAttempts: maxAttempts,
		attempts: make([][]rune, 0, maxAttempts),
		feedbacks: make([]feedback, 0, maxAttempts),
	}
	return g, nil
}

// NewWithSolution creates a new Game instance with a specific solution (useful for testing)
func NewWithSolution(playerInput io.Reader, solution string, maxAttempts int) *Game {
	return &Game{
		reader: bufio.NewReader(playerInput),
		solution: splitToUppercaseCharacters(solution),
		maxAttempts: maxAttempts,
		attempts: make([][]rune, 0, maxAttempts),
		feedbacks: make([]feedback, 0, maxAttempts),
	}
}

// GetSolution returns the solution (useful for testing or debugging)
func (g *Game) GetSolution() string {
	return string(g.solution)
}

// GetMaxAttempts returns the maximum number of attempts allowed
func (g *Game) GetMaxAttempts() int {
	return g.maxAttempts
}

// GetCurrentAttempt returns the current attempt number (1-based)
func (g *Game) GetCurrentAttempt() int {
	return len(g.attempts) + 1
}

// GetAttempts returns all previous attempts
func (g *Game) GetAttempts() []string {
	attempts := make([]string, len(g.attempts))
	for i, attempt := range g.attempts {
		attempts[i] = string(attempt)
	}
	return attempts
}

// GetFeedbacks returns all previous feedbacks
func (g *Game) GetFeedbacks() []string {
	feedbacks := make([]string, len(g.feedbacks))
	for i, fb := range g.feedbacks {
		feedbacks[i] = fb.String()
	}
	return feedbacks
}

// IsGameOver returns true if the game is finished (won or lost)
func (g *Game) IsGameOver() bool {
	return g.IsWon() || g.IsLost()
}

// IsWon returns true if the player has won the game
func (g *Game) IsWon() bool {
	if len(g.attempts) == 0 {
		return false
	}
	lastAttempt := g.attempts[len(g.attempts)-1]
	return slices.Equal(lastAttempt, g.solution)
}

// IsLost returns true if the player has lost the game
func (g *Game) IsLost() bool {
	return len(g.attempts) >= g.maxAttempts && !g.IsWon()
}

// MakeGuess processes a guess and returns the feedback
func (g *Game) MakeGuess(guessStr string) (feedback, error) {
	if g.IsGameOver() {
		return nil, fmt.Errorf("game is already over")
	}

	guess := splitToUppercaseCharacters(guessStr)
	
	if err := g.validateGuess(guess); err != nil {
		return nil, err
	}

	fb := computeFeedback(guess, g.solution)
	
	g.attempts = append(g.attempts, guess)
	g.feedbacks = append(g.feedbacks, fb)
	
	return fb, nil
}

func (g *Game) ask() []rune {
	for {
		playerInput, _, err := g.reader.ReadLine()
		if err != nil {
			_, _ = fmt.Fprintf(os.Stderr, "Error reading input: %s\n", err.Error())
			continue
		}

		guess := splitToUppercaseCharacters(string(playerInput))

		if len(guess) != len(g.solution) {
			_, _ = fmt.Fprintf(os.Stderr, "Incorrect length, expected %d characters, got %d.\n", len(g.solution), len(guess))
			continue
		}
		
		return guess
	}
}

func (g *Game) validateGuess (guess []rune) error {
	if len(guess) != len(g.solution) {
		return fmt.Errorf("expected %d, got %d, %w", len(g.solution), len(guess), ErrInvalidWordLength)
	}

	return nil
}

func splitToUppercaseCharacters(input string) []rune {
	return []rune(strings.ToUpper(input))
}

// Play starts the interactive game (for console use)
func (g *Game) Play() {
	fmt.Println("Welcome to Gordle!")
	fmt.Printf("Today's word is %d characters long.\n", len(g.solution))
	fmt.Printf("You have %d attempts to guess the word.\n", g.maxAttempts)
	fmt.Printf("Enter a guess: ")
	
	for currentAttempt := 1; currentAttempt <= g.maxAttempts; currentAttempt++ {
		guess := g.ask()

		fb := computeFeedback(guess, g.solution)

		fmt.Println(fb.String())

		if slices.Equal(guess, g.solution) {
			fmt.Printf("Congratulations! You've guessed the word in %d attempts!\n", currentAttempt)
			return
		} else {
			fmt.Printf("Attempt %d: Incorrect guess. You have %d attempts remaining.\n", currentAttempt, g.maxAttempts-currentAttempt)
		}
	}

	fmt.Printf("Game over! The correct word was: %s\n", string(g.solution))
}

// computeFeedback verifies every character of the guess against
// the solution.
func computeFeedback(guess, solution []rune) feedback {
    // initialise holders for marks
    result := make(feedback, len(guess))
    used := make([]bool, len(solution))

    if len(guess) != len(solution) {
        _, _ = fmt.Fprintf(os.Stderr, "Internal error! Guess and solution" +
            " have different lengths: %d vs %d", len(guess), len(solution))
        return result
    }

    // check for correct letters
    for posInGuess, character := range guess {
        if character == solution[posInGuess] {
            result[posInGuess] = correctPosition
            used[posInGuess] = true
        }
    }

    // look for letters in the wrong position
    for posInGuess, character := range guess {
        if result[posInGuess] != absentCharacter {
            // The character has already been marked, ignore it.
            continue
        }

        for posInSolution, target := range solution {
            if used[posInSolution] {
                // The letter of the solution is already assigned
                // to a letter of the guess.
                // Skip to the next letter of the solution.
                continue
            }

            if character == target {
                result[posInGuess] = wrongPosition
                used[posInSolution] = true
                // Skip to the next letter of the guess.
                break
            }
        }
    }

    return result
}
