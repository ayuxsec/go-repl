package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	// 1. Initialize the scanner to read from Standard Input
	scanner := bufio.NewScanner(os.Stdin)

	fmt.Println("Simple Go REPL")
	fmt.Println("-----------------")
	fmt.Print("> ")

	// 4. Loop: scanner.Scan() blocks until the user presses Enter
	for scanner.Scan() {
		// 1. Read: Get the text input and trim whitespace
		input := strings.TrimSpace(scanner.Text())

		// 2. Eval: Basic logic to handle commands
		if len(input) == 0 {
			fmt.Print("> ")
			continue
		}

		if input == "exit" || input == "quit" {
			fmt.Println("Goodbye!")
			break
		}

		// 3. Print: Process the input and show the result
		result := processInput(input)
		fmt.Println(result)

		// Reset prompt for the next loop
		fmt.Print("> ")
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "reading standard input:", err)
	}
}

// processInput acts as our "Eval" engine
func processInput(input string) string {
	switch input {
	case "help":
		return "Available commands: help, hello, exit"
	case "hello":
		return "Hello there! How can I help you today?"
	default:
		return fmt.Sprintf("You typed: %s (Unknown command)", input)
	}
}
