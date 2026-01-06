package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	runShell()
}

// runShell starts the interactive loop
func runShell() {
	inputReader := bufio.NewScanner(os.Stdin)

	printBanner()
	printPrompt()

	for inputReader.Scan() {
		userCommand := readCommand(inputReader)

		if shouldIgnore(userCommand) {
			printPrompt()
			continue
		}

		if shouldExit(userCommand) {
			fmt.Println("Goodbye!")
			break
		}

		output := executeCommand(userCommand)
		fmt.Println(output)

		printPrompt()
	}

	if err := inputReader.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "input error:", err)
	}
}

// readCommand reads and cleans user input
func readCommand(scanner *bufio.Scanner) string {
	return strings.TrimSpace(scanner.Text())
}

// executeCommand routes commands to handlers
func executeCommand(command string) string {
	switch command {
	case "help":
		return handleHelp()
	case "hello":
		return handleHello()
	default:
		return handleUnknown(command)
	}
}

// ---- Command handlers ----

func handleHelp() string {
	return "Available commands: help, hello, exit"
}

func handleHello() string {
	return "Hello there! How can I help you today?"
}

func handleUnknown(command string) string {
	return fmt.Sprintf("Unknown command: %s", command)
}

// ---- Utility helpers ----

func shouldExit(command string) bool {
	return command == "exit" || command == "quit"
}

func shouldIgnore(command string) bool {
	return len(command) == 0
}

func printPrompt() {
	fmt.Print("> ")
}

func printBanner() {
	fmt.Println("Simple Go Shell")
	fmt.Println("-----------------")
}
