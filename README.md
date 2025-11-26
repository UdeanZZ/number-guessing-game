# Number Guessing Game

A simple command-line number guessing game built with Go where players try to guess a randomly generated number between 1 and 100.

**Project URL:** https://roadmap.sh/projects/number-guessing-game

## Description

This is a CLI-based game where the computer randomly selects a number and the user has to guess it within a limited number of attempts. The game provides feedback after each guess, telling the player whether their guess is too high or too low.

## Features

- **Random Number Generation**: Computer selects a random number between 1 and 100
- **Multiple Difficulty Levels**:
  - Easy: 10 chances
  - Medium: 5 chances
  - Hard: 3 chances
- **Input Validation**: Ensures users enter valid numbers within the correct range
- **Helpful Feedback**: Tells players if their guess is too high or too low
- **Attempt Tracking**: Displays the number of attempts when the player wins
- **Win/Lose Conditions**: Congratulates winners or reveals the answer when chances run out

## Requirements

- Go 1.20 or higher

## Installation

1. Clone or download this repository
2. Navigate to the project directory:
   ```bash
   cd number-guessing-game
   ```

## How to Run

### Option 1: Run directly with Go

```bash
go run .
```

### Option 2: Build and run the executable

```bash
# Build the executable
go build -o number-guessing-game.exe

# Run the executable
./number-guessing-game.exe
```

### Option 3: Install to GOPATH

```bash
# Install the game
go install .

# Run from anywhere
number-guessing-game.exe
```

## How to Play

1. When the game starts, you'll see a welcome message
2. Select your difficulty level (1, 2, or 3)
3. Enter your guess when prompted
4. The game will tell you if your guess is too high or too low
5. Keep guessing until you find the correct number or run out of chances
6. Try to guess the number in as few attempts as possible!

## Sample Gameplay

```
Welcome to the Number Guessing Game!
I'm thinking of a number between 1 and 100.

Please select the difficulty level:
1. Easy (10 chances)
2. Medium (5 chances)
3. Hard (3 chances)

Enter your choice: 2

Great! You have selected the Medium difficulty level.
Let's start the game!

Enter your guess: 50
Incorrect! The number is less than 50.

Enter your guess: 25
Incorrect! The number is greater than 25.

Enter your guess: 35
Incorrect! The number is less than 35.

Enter your guess: 30
Congratulations! You guessed the correct number in 4 attempts.
```

## Project Structure

```
number-guessing-game/
├── main.go       # Main game logic
├── go.mod        # Go module file
└── README.md     # Project documentation
```

## Code Overview

The game consists of three main functions:

- **`main()`**: Entry point that orchestrates the game flow
- **`selectDifficulty()`**: Handles difficulty selection and returns the number of chances
- **`getDifficultyName()`**: Converts the number of chances to a readable difficulty name

## Learning Objectives

This project demonstrates:

- Basic Go syntax and structure
- User input handling with `bufio`
- Random number generation
- Control flow (loops, conditionals, switch statements)
- Error handling and input validation
- String manipulation
- Formatted output

## License

This project is open source and available for educational purposes.

## Acknowledgments

Project idea from [roadmap.sh](https://roadmap.sh/projects/number-guessing-game)
