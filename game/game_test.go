package game

import (
    "errors"
    "testing"
    "strings"
)

func TestGameValidateGuess(t *testing.T) {
    tt := map[string]struct {
        word     []rune
        expected error
    }{
        "nominal": {
            word:     []rune("GUESS"),
            expected: nil,
        },
        "too long": {
            word:     []rune("POCKET"),
            expected: ErrInvalidWordLength,
        },
    }

    for name, tc := range tt {
        t.Run(name, func(t *testing.T) {
            // Create a test game with a 5-letter solution
            corpus := []string{"HELLO"}
            g, err := New(strings.NewReader(""), corpus, 6)
            if err != nil {
                t.Fatalf("Failed to create game: %v", err)
            }

            err = g.validateGuess(tc.word)
            if !errors.Is(err, tc.expected) {
                t.Errorf("%c, expected %q, got %q", 
                    tc.word, tc.expected, err)
            }
        })
    }
}

func TestComputeFeedback(t *testing.T) {
    tt := map[string]struct {
        guess            string
        solution         string
        expectedFeedback feedback
    }{
        "nominal": {
            guess:            "hello",
            solution:         "hello",
            expectedFeedback: feedback{correctPosition, correctPosition, correctPosition, correctPosition, correctPosition},
        },
        "double character": {
            guess:            "hello",
            solution:         "llama",
            expectedFeedback: feedback{absentCharacter, absentCharacter, wrongPosition, wrongPosition, absentCharacter},
        },
        "double character with wrong answer": {
            guess:            "llama",
            solution:         "hello",
            expectedFeedback: feedback{wrongPosition, wrongPosition, absentCharacter, absentCharacter, absentCharacter},
        },
        "two identical, but not in the right position": {
            guess:            "hlleo",
            solution:         "hello",
            expectedFeedback: feedback{
                correctPosition, 
                wrongPosition, 
                correctPosition, 
                wrongPosition, 
                correctPosition},
        },
    }

    for name, tc := range tt {
        t.Run(name, func(t *testing.T) {
            fb := computeFeedback([]rune(tc.guess), []rune(tc.solution))
            if !tc.expectedFeedback.Equal(fb) {
                t.Errorf(
                    "guess: %q, got the wrong feedback, wanted %v, got %v", 
                    tc.guess, tc.expectedFeedback, fb)
            }
        })
    }
}

func TestGameMakeGuess(t *testing.T) {
    g := NewWithSolution(strings.NewReader(""), "HELLO", 6)
    
    // Test correct guess
    fb, err := g.MakeGuess("HELLO")
    if err != nil {
        t.Errorf("Expected no error, got %v", err)
    }
    
    expectedFb := feedback{correctPosition, correctPosition, correctPosition, correctPosition, correctPosition}
    if !expectedFb.Equal(fb) {
        t.Errorf("Expected feedback %v, got %v", expectedFb, fb)
    }
    
    if !g.IsWon() {
        t.Error("Expected game to be won")
    }
    
    if !g.IsGameOver() {
        t.Error("Expected game to be over")
    }
}

func TestGameState(t *testing.T) {
    g := NewWithSolution(strings.NewReader(""), "HELLO", 3)
    
    if g.GetCurrentAttempt() != 1 {
        t.Errorf("Expected current attempt to be 1, got %d", g.GetCurrentAttempt())
    }
    
    if g.GetSolution() != "HELLO" {
        t.Errorf("Expected solution to be HELLO, got %s", g.GetSolution())
    }
    
    if g.GetMaxAttempts() != 3 {
        t.Errorf("Expected max attempts to be 3, got %d", g.GetMaxAttempts())
    }
    
    // Make a wrong guess
    g.MakeGuess("WORLD")
    
    if g.GetCurrentAttempt() != 2 {
        t.Errorf("Expected current attempt to be 2, got %d", g.GetCurrentAttempt())
    }
    
    attempts := g.GetAttempts()
    if len(attempts) != 1 || attempts[0] != "WORLD" {
        t.Errorf("Expected attempts to be [WORLD], got %v", attempts)
    }
    
    // Make two more wrong guesses to lose
    g.MakeGuess("WRONG")
    g.MakeGuess("GUESS")
    
    if !g.IsLost() {
        t.Error("Expected game to be lost")
    }
    
    if !g.IsGameOver() {
        t.Error("Expected game to be over")
    }
}
