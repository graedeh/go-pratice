package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	fmt.Println("CLI Calculator")
	fmt.Println("WELCOME TO CLI CALCULATOR")

	for {
		fmt.Print("> ")
		if !scanner.Scan() {
			fmt.Println("\nGoodbye!")
			return
		}

		input := strings.TrimSpace(scanner.Text())
		if input == "" {
			continue
		}

		args := strings.Fields(input)
		cmd := strings.ToLower(args[0])

		switch cmd {
		case "quit":
			fmt.Println("Goodbye!")
			return
		case "help":
			printHelp()
		case "add", "sub", "mul", "div":
			run(cmd, args)
		default:
			fmt.Println("✗ Unknown command type a valid command")
		}
	}
}
func printHelp() {
	fmt.Println("\nAvailable commands:")
	fmt.Println("  add <a> <b>   → addition")
	fmt.Println("  sub <a> <b>   → subtraction")
	fmt.Println("  mul <a> <b>   → multiplication")
	fmt.Println("  div <a> <b>   → division")
	fmt.Println("  help          → show this help message")
	fmt.Println("  quit          → exit the calculator\n")
}

func run(cmd string, args []string) {
	if len(args) != 3 {
		fmt.Println("✗ Error: Expected exactly 2 arguments. Example: add 5 3")
		return
	}
	var a, b float64
	_, err1 := fmt.Sscan(args[1], &a)
	_, err2 := fmt.Sscan(args[2], &b)
	if err1 != nil || err2 != nil {
		fmt.Println("✗ Error: Arguments must be valid numbers.")
		return
	}
	switch cmd {
	case "add":
		fmt.Println("✦ Result:", a+b)
	case "sub":
		fmt.Println("✦ Result:", a-b)
	case "mul":
		fmt.Println("✦ Result:", a*b)
	case "div":
		if b == 0 {
			fmt.Println("✗ Error: CANNOT DIVIDE BY ZERO")
			return
		}
		fmt.Println("✦ Result:", a/b)
	}
}