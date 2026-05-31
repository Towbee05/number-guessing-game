# Number Guessing Game

A CLI-based number guessing game built with Go and [Cobra](https://github.com/spf13/cobra). This project was submitted as a task to [roadmap.sh](https://roadmap.sh/projects/number-guessing-game)

## How to Play

1. Select a difficulty level (Easy, Medium, or Hard) — harder difficulties give fewer attempts.
2. Guess a number within the range. After each guess, you'll be told if your guess is too high or too low.
3. Guess correctly within the allowed attempts to win!

## Installation

```bash
git clone https://github.com/<your-username>/number_guessing.git
cd number_guessing
go build -o number_guessing
./number_guessing
```

## Difficulty Levels

| Level  | Range   | Attempts |
|--------|---------|----------|
| Easy   | 1 – 100 | 10       |
| Medium | 1 – 100 | 5        |
| Hard   | 1 – 100 | 3        |
