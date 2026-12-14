// Command checker takes integers as arguments, reads push-swap instructions
// on the standard input, executes them and prints OK on the standard output
// if stack a ends up sorted with stack b empty, KO otherwise.
//
// Usage:
//
//	echo -e "rra\npb\nsa\nrra\npa" | ./checker "3 2 1 0"
//
// On invalid input (a value that is not an integer, a duplicate, or an
// instruction that does not exist) it prints "Error" on the standard error
// and exits with status 1. Without argument it prints nothing.
package main

import (
	"fmt"
	"os"

	"push-swap/internal/parser"
	"push-swap/internal/stack"
)

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		return
	}

	numbers, err := parser.Parse(args)
	if err != nil {
		fail()
	}

	// Every instruction is read and validated before any of them is executed.
	instructions, err := parser.ParseInstructions(os.Stdin)
	if err != nil {
		fail()
	}

	s := stack.New(numbers)
	for _, instruction := range instructions {
		if err := s.Apply(instruction); err != nil {
			fail()
		}
	}

	if s.IsSorted() {
		fmt.Println("OK")
	} else {
		fmt.Println("KO")
	}
}

func fail() {
	fmt.Fprintln(os.Stderr, "Error")
	os.Exit(1)
}
