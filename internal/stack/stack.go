// Package stack implements the two stacks (a and b) of the push-swap
// project and the 11 instructions that can be applied to them.
//
// In both stacks the element at index 0 is the top of the stack.
package stack

import "fmt"

// Instructions lists the names of the 11 valid push-swap instructions.
var Instructions = []string{
	"sa", "sb", "ss",
	"pa", "pb",
	"ra", "rb", "rr",
	"rra", "rrb", "rrr",
}

// Stack holds the two stacks of the project.
type Stack struct {
	A []int
	B []int
}

// New returns a Stack whose stack a contains a copy of values (values[0] is
// the top) and whose stack b is empty.
func New(values []int) *Stack {
	a := make([]int, len(values))
	copy(a, values)
	return &Stack{A: a, B: []int{}}
}

// Clone returns an independent copy of the stacks.
func (s *Stack) Clone() *Stack {
	a := make([]int, len(s.A))
	copy(a, s.A)
	b := make([]int, len(s.B))
	copy(b, s.B)
	return &Stack{A: a, B: b}
}

// IsValid reports whether name is one of the 11 push-swap instructions.
func IsValid(name string) bool {
	for _, instruction := range Instructions {
		if instruction == name {
			return true
		}
	}
	return false
}

// Apply executes one instruction. It returns an error if the instruction does
// not exist. An instruction that cannot act (for example pa when b is empty,
// or sa on a stack with fewer than two elements) does nothing.
func (s *Stack) Apply(name string) error {
	switch name {
	case "sa":
		swap(s.A)
	case "sb":
		swap(s.B)
	case "ss":
		swap(s.A)
		swap(s.B)
	case "pa":
		push(&s.B, &s.A)
	case "pb":
		push(&s.A, &s.B)
	case "ra":
		rotate(s.A)
	case "rb":
		rotate(s.B)
	case "rr":
		rotate(s.A)
		rotate(s.B)
	case "rra":
		reverseRotate(s.A)
	case "rrb":
		reverseRotate(s.B)
	case "rrr":
		reverseRotate(s.A)
		reverseRotate(s.B)
	default:
		return fmt.Errorf("unknown instruction %q", name)
	}
	return nil
}

// IsSorted reports whether stack a is sorted in ascending order (smallest at
// the top) and stack b is empty.
func (s *Stack) IsSorted() bool {
	if len(s.B) != 0 {
		return false
	}
	for i := 1; i < len(s.A); i++ {
		if s.A[i-1] > s.A[i] {
			return false
		}
	}
	return true
}

// swap exchanges the first two elements of x.
func swap(x []int) {
	if len(x) < 2 {
		return
	}
	x[0], x[1] = x[1], x[0]
}

// push moves the top element of *from onto the top of *to.
func push(from, to *[]int) {
	if len(*from) == 0 {
		return
	}
	value := (*from)[0]
	*from = (*from)[1:]
	*to = append([]int{value}, *to...)
}

// rotate shifts all elements up by one: the first becomes the last.
func rotate(x []int) {
	if len(x) < 2 {
		return
	}
	first := x[0]
	copy(x, x[1:])
	x[len(x)-1] = first
}

// reverseRotate shifts all elements down by one: the last becomes the first.
func reverseRotate(x []int) {
	if len(x) < 2 {
		return
	}
	last := x[len(x)-1]
	copy(x[1:], x[:len(x)-1])
	x[0] = last
}
