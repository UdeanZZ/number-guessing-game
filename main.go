package main

// Import necessary packages for the game
import (
	"bufio"     // For reading user input from the console
	"fmt"       // For formatted I/O (printing to console)
	"math/rand" // For generating random numbers
	"os"        // For accessing standard input (os.Stdin)
	"strconv"   // For converting strings to integers
	"strings"   // For string manipulation (trimming whitespace)
	"time"      // For seeding the random number generator with current time
)

// selectDifficulty prompts the user to choose a difficulty level
// and returns the corresponding number of chances
// Returns: 10 for Easy, 5 for Medium, 3 for Hard
func selectDifficulty() int {
	// Create a new scanner for reading user input
	scanner := bufio.NewScanner(os.Stdin)

	// Loop until user provides valid input (1, 2, or 3)
	for {
		// Display difficulty options
		fmt.Println("Please select the difficulty level:")
		fmt.Println("1. Easy (10 chances)")
		fmt.Println("2. Medium (5 chances)")
		fmt.Println("3. Hard (3 chances)")
		fmt.Println()
		fmt.Print("Enter your choice: ")

		// Read user's choice
		scanner.Scan()
		choice := strings.TrimSpace(scanner.Text())

		// Use switch statement to handle different difficulty choices
		switch choice {
		case "1":
			return 10 // Easy mode: 10 chances
		case "2":
			return 5 // Medium mode: 5 chances
		case "3":
			return 3 // Hard mode: 3 chances
		default:
			// Invalid input - show error and loop again
			fmt.Println("Invalid choice! Please select 1, 2, or 3.")
			fmt.Println()
		}
	}
}

// getDifficultyName converts the number of chances to a difficulty name
// This is a helper function to display user-friendly difficulty names
// Parameter: chances - the number of attempts allowed (10, 5, or 3)
// Returns: the difficulty name as a string ("Easy", "Medium", or "Hard")
func getDifficultyName(chances int) string {
	switch chances {
	case 10:
		return "Easy"
	case 5:
		return "Medium"
	case 3:
		return "Hard"
	default:
		// Fallback case (should never happen in normal operation)
		return "Unknown"
	}
}

// main is the entry point of the program
func main() {
	// Create a new random number generator with a seed based on current time
	// This ensures we get different random numbers each time the game runs
	// rand.NewSource creates a source of random numbers, and rand.New wraps it
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))

	// Generate a random number between 1 and 100 (inclusive)
	// rng.Intn(100) generates 0-99, so we add 1 to get 1-100
	targetNumber := rng.Intn(100) + 1

	// Display welcome message and game rules to the user
	fmt.Println("Welcome to the Number Guessing Game!")
	fmt.Println("I'm thinking of a number between 1 and 100.")
	fmt.Println() // Print empty line for better readability

	// Get difficulty level from user and set number of chances accordingly
	// This function returns 10, 5, or 3 based on user's choice
	chances := selectDifficulty()

	// Confirm the selected difficulty level to the user
	fmt.Printf("\nGreat! You have selected the %s difficulty level.\n", getDifficultyName(chances))
	fmt.Println("Let's start the game!")
	fmt.Println()

	// Initialize game variables
	attempts := 0 // Track how many guesses the user has made
	// Create a scanner to read user input from the console
	scanner := bufio.NewScanner(os.Stdin)

	// Main game loop - continues until user runs out of chances
	for attempts < chances {
		// Prompt user for their guess
		fmt.Print("Enter your guess: ")
		// Read the entire line of input
		scanner.Scan()
		// Remove any leading/trailing whitespace from the input
		input := strings.TrimSpace(scanner.Text())

		// Convert the string input to an integer
		// strconv.Atoi returns the number and an error (if conversion fails)
		guess, err := strconv.Atoi(input)
		if err != nil {
			// If conversion failed (user entered non-numeric input), show error and ask again
			fmt.Println("Invalid input! Please enter a valid number.")
			continue // Skip to next iteration without counting this as an attempt
		}

		// Validate that the guess is within the valid range (1-100)
		if guess < 1 || guess > 100 {
			fmt.Println("Please enter a number between 1 and 100.")
			continue // Skip to next iteration without counting this as an attempt
		}

		// Increment the attempt counter (only valid guesses count)
		attempts++

		// Check if the guess matches the target number
		if guess == targetNumber {
			// User won! Display congratulations and exit the game
			fmt.Printf("Congratulations! You guessed the correct number in %d attempts.\n", attempts)
			return // Exit the main function, ending the program
		} else if guess < targetNumber {
			// Guess was too low, give a hint
			fmt.Printf("Incorrect! The number is greater than %d.\n", guess)
		} else {
			// Guess was too high, give a hint
			fmt.Printf("Incorrect! The number is less than %d.\n", guess)
		}
		fmt.Println() // Print empty line for better readability
	}

	// If we exit the loop, user has run out of chances without guessing correctly
	fmt.Printf("Sorry! You've run out of chances. The correct number was %d.\n", targetNumber)
}
