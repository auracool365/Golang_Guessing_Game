package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"strings"
)

func guessingGame(rangeNumber int) {

	// Manually seeding the random number generator: Used to be Very important for generating random items in Go pre 1.20 version.
	// Seeding with the current time ensures that we get a different sequence of random numbers each time we run the program.
	// rand.Seed(time.Now().UnixNano())

	// Seeding has now be deprecated since Go 1.20. The random number generator is automatically seeded with a value
	// derived from the current time, so you no longer need to manually seed it.
	numberToGuess := rand.Intn(rangeNumber) + 1

	fmt.Printf("Welcome to the Guessing Game! Guess a number between 1 and %d.\n", rangeNumber)
	attempts := 0

	// Efficiently clears the input buffer each time, similar to getline() in C++ 
	reader := bufio.NewReader(os.Stdin) 

	for {
		// Read user input
		attempts++
		fmt.Print("Enter a number: ")
		userInput, err := reader.ReadString('\n')

		if err != nil {
			fmt.Println("Error reading input OR invalid input. Please try again.")
			continue
		}

		userInput = strings.TrimSpace(userInput)

		// Typecase the input to an integer
		guessedNumber, err := strconv.Atoi(userInput)
		if err != nil {
			fmt.Println("Invalid input. Please enter a valid number.")
			continue
		}

		// make sure guess is within the valid range
		if guessedNumber < 1 || guessedNumber > rangeNumber {
			fmt.Printf("Invalid input. Please enter a number between 1 and %d.\n", rangeNumber)
			continue
		}

		// Core game logic
		if guessedNumber < numberToGuess {
			fmt.Printf("%d is too low. Try again.\n", guessedNumber)
		}
		if guessedNumber > numberToGuess {
			fmt.Printf("%d is too high. Try again.\n", guessedNumber)
		}
		if guessedNumber == numberToGuess {
			fmt.Printf("Congratulations! You guessed the number %d.\n", numberToGuess)
			break
		}

		// If the attempts exceeds 5, give the user option to quit and reveal the number or continue playing 
		if attempts == 5 {
			fmt.Printf("You've made %d attempts. Do you want to quit? (yes(y)/no(n)): ", attempts)
			quitInput, err := reader.ReadString('\n')
			if err != nil {
				fmt.Println("Error reading input. Please try again.")
				continue
			}
			quitInput = strings.TrimSpace(strings.ToLower(quitInput))
			if quitInput == "yes" || quitInput == "y" {
				fmt.Printf("The number was %d. Better luck next time!\n", numberToGuess)
				break
			} else if quitInput == "no" || quitInput == "n" {
				fmt.Println("Continuing the game. Good luck!")
				continue
			} else {
				fmt.Println("Invalid input. Please enter 'yes' or 'no'.")
				continue
			}
		}
	}
	if attempts == 1 {
		fmt.Printf("You got it after the first attempt. Excellent Performance!\n")
	} else if attempts > 1 && attempts <= 3 {
		fmt.Printf("You guessed the number in %d attempts. Great job!\n", attempts)
	} else if attempts <= 5 {
		fmt.Printf("You guessed the number in %d attempts, missed top 3. Do better next time!\n", attempts)
	} else {
		fmt.Printf("You finally did it in %d attempts after refusing to quit! Congratulations!\n", attempts)
	}
}

func main() {
	guessingGame(10)
}
