// Package parser validates the untrusted input of both programs: the list of
// integers given as arguments and the instructions read by the checker.
//
// In the forensic context of the project, a value that is not an integer or
// that appears twice means the export is corrupted or tampered with, so the
// whole input is rejected.
package parser

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"

	"push-swap/internal/stack"
)

var (
	// ErrNotInteger is returned when a value is not a valid integer.
	ErrNotInteger = errors.New("not an integer")
	// ErrDuplicate is returned when the same integer appears twice.
	ErrDuplicate = errors.New("duplicate value")
	// ErrBadInstruction is returned when an instruction does not exist or is
	// badly formatted.
	ErrBadInstruction = errors.New("invalid instruction")
)

// Parse converts the command line arguments into a list of integers.
//
// Each argument may hold one integer ("3" "2" "1") or several integers
// separated by spaces ("3 2 1"); both forms can be mixed. The first integer
// is the top of the stack. Parse fails on the first value that is not an
// integer (or does not fit in an int) and on any duplicate. No argument, or
// only empty arguments, give an empty list and no error.
func Parse(args []string) ([]int, error) {
	var numbers []int
	seen := make(map[int]struct{})

	for _, arg := range args {
		for _, token := range strings.Fields(arg) {
			n, err := strconv.Atoi(token)
			if err != nil {
				return nil, fmt.Errorf("%w: %q", ErrNotInteger, token)
			}
			if _, exists := seen[n]; exists {
				return nil, fmt.Errorf("%w: %d", ErrDuplicate, n)
			}
			seen[n] = struct{}{}
			numbers = append(numbers, n)
		}
	}
	return numbers, nil
}

// ParseInstructions reads instructions from r, one per line. Blank lines
// (including the one produced by a trailing "\n") and "\r" characters are
// ignored. It fails if any line is not one of the 11 valid instructions;
// matching is exact and case sensitive.
func ParseInstructions(r io.Reader) ([]string, error) {
	var instructions []string

	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := strings.TrimRight(scanner.Text(), "\r")
		if strings.TrimSpace(line) == "" {
			continue
		}
		if !stack.IsValid(line) {
			return nil, fmt.Errorf("%w: %q", ErrBadInstruction, line)
		}
		instructions = append(instructions, line)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return instructions, nil
}
