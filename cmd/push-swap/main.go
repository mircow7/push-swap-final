// Command push-swap prints the shortest list of push-swap instructions it
// can find to sort the integers received as arguments.
//
// Usage:
//
//	./push-swap "2 1 3 6 5 8"
//
// Instructions are separated by "\n". On invalid input (a value that is not
// an integer, or a duplicate) it prints "Error" on the standard error and
// exits with status 1. Without argument it prints nothing.
package main

import (
	"bufio"
	"fmt"
	"os"

	"push-swap/internal/parser"
	"push-swap/internal/solver"
)

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		return
	}

	numbers, err := parser.Parse(args)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error")
		os.Exit(1)
	}

	out := bufio.NewWriter(os.Stdout)
	for _, instruction := range solver.Solve(numbers) {
		out.WriteString(instruction)
		out.WriteByte('\n')
	}
	if err := out.Flush(); err != nil {
		fmt.Fprintln(os.Stderr, "Error")
		os.Exit(1)
	}
}
