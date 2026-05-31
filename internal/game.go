package internal

import (
	"fmt"
	"math/rand/v2"
	"strings"
	"time"
)

var difficultyLevels = []string{"easy", "medium", "hard"}
var difficultyLevel string

func selectDifficultyLevel() (int, int, int, string) {
	// returns min_guesses, max_guesses, attempts, difficulty
	fmt.Println("Select difficulty level: ")
	fmt.Println("1. EASY, { MIN: 1, MAX: 100, ATTEMPTS: 10 }")
	fmt.Println("2. MEDIUM, { MIN: 1, MAX: 100, ATTEMPTS: 5}")
	fmt.Println("3. HARD, { MIN: 1, MAX: 100, ATTEMPTS: 3 }")
	fmt.Println("Select difficulty (1-3): ")
	var difficulty int
	fmt.Print("> ")
	fmt.Scan(&difficulty)
	switch difficulty {
	case 1:
		return 1, 100, 10, "EASY"
	case 2:
		return 1, 100, 5, "MEDIUM"
	default:
		return 1, 100, 3, "HARD"
	}
}

func Game() {
	fmt.Println("Welcome to TOBI guessing game")
	min, max, attempts, level := selectDifficultyLevel()
	fmt.Printf(`
		╔══════════════════════════════════════════╗
 		║       🎯 NUMBER GUESSING GAME 🎯         ║
 		╚══════════════════════════════════════════╝
Welcome, brave guesser! Can you crack the code?
    
📋 HOW TO PLAY:
    • I've picked a secret number between %d and %d.
    • You have %d attempts to guess it.
    • After each guess, I'll tell you if you're too HIGH or too LOW.
    • Guess correctly to win!

⚡ DIFFICULTY: [%v]
🎮 ATTEMPTS:   [%d]
🔢 RANGE:      [%d] – [%d]
    
Good luck! 🍀

─────────────────────────────────────────
    Press ENTER to begin.
─────────────────────────────────────────
        
`, min, max, attempts, level, attempts, min, max)
	fmt.Scanln()
	var playing = true
	for playing {
		computerGuess := rand.IntN(max + 1)
		var playerGuess int
		counter := 0
		start_time := time.Now()
		for playerGuess != computerGuess {
			fmt.Println("Enter a number: ")
			fmt.Scanln(&playerGuess)
			if playerGuess < computerGuess {
				fmt.Println("⬇️ Incorrect: Your guess is smaller than computer's guess. Try again")
				fmt.Println("")
			} else if playerGuess > computerGuess {
				fmt.Println("⬆️ Incorrect: Your guess is greater than computer's guess. Try again")
				fmt.Println("")
			} else {
				end_time := time.Now()
				fmt.Printf("🏆 Congratulations! You correctly guessed the number in %d attempts.\n", counter+1)
				fmt.Printf("⏱️  You finished in %.0f seconds\n", end_time.Sub(start_time).Seconds())

				var anotherRound string
				fmt.Println("Do you wish to start another round? Enter Y for yes, N for No.")
				fmt.Scan(&anotherRound)
				if strings.ToLower(anotherRound) == "y" || strings.ToLower(anotherRound) == "yes" {
					Game()
				} else {
					return
				}
			}
			counter++
			if counter >= attempts {
				fmt.Println("😔 You used up your allowed attempts. Please start over.")
				fmt.Printf("Correct guess is: %d\n", computerGuess)

				var anotherRound string
				fmt.Println("Do you wish to start another round? Enter Y for yes, N for No.")
				fmt.Scan(&anotherRound)
				if strings.ToLower(anotherRound) == "y" {
					Game()
				} else {
					return
				}
			}
		}
	}
}
