package stack

import (
	"reflect"
	"testing"
)

func TestApply(t *testing.T) {
	tests := []struct {
		name  string
		a, b  []int
		instr string
		wantA []int
		wantB []int
	}{
		{"sa", []int{1, 2, 3}, nil, "sa", []int{2, 1, 3}, nil},
		{"sb", nil, []int{1, 2, 3}, "sb", nil, []int{2, 1, 3}},
		{"ss", []int{1, 2}, []int{3, 4}, "ss", []int{2, 1}, []int{4, 3}},
		{"pa", []int{1}, []int{2, 3}, "pa", []int{2, 1}, []int{3}},
		{"pb", []int{1, 2}, []int{3}, "pb", []int{2}, []int{1, 3}},
		{"ra", []int{1, 2, 3}, nil, "ra", []int{2, 3, 1}, nil},
		{"rb", nil, []int{1, 2, 3}, "rb", nil, []int{2, 3, 1}},
		{"rr", []int{1, 2, 3}, []int{4, 5, 6}, "rr", []int{2, 3, 1}, []int{5, 6, 4}},
		{"rra", []int{1, 2, 3}, nil, "rra", []int{3, 1, 2}, nil},
		{"rrb", nil, []int{1, 2, 3}, "rrb", nil, []int{3, 1, 2}},
		{"rrr", []int{1, 2, 3}, []int{4, 5, 6}, "rrr", []int{3, 1, 2}, []int{6, 4, 5}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := New(tt.a)
			s.B = append([]int{}, tt.b...)
			if err := s.Apply(tt.instr); err != nil {
				t.Fatalf("Apply(%q) returned error: %v", tt.instr, err)
			}
			if !equal(s.A, tt.wantA) || !equal(s.B, tt.wantB) {
				t.Errorf("after %s: a=%v b=%v, want a=%v b=%v",
					tt.instr, s.A, s.B, tt.wantA, tt.wantB)
			}
		})
	}
}

func TestApplyDoesNothingWhenImpossible(t *testing.T) {
	for _, instr := range Instructions {
		s := New(nil)
		if err := s.Apply(instr); err != nil {
			t.Errorf("%s on empty stacks: unexpected error %v", instr, err)
		}
		if len(s.A) != 0 || len(s.B) != 0 {
			t.Errorf("%s on empty stacks changed them: a=%v b=%v", instr, s.A, s.B)
		}
	}

	s := New([]int{7})
	for _, instr := range []string{"sa", "ra", "rra", "pa", "rb", "rrb", "sb"} {
		if err := s.Apply(instr); err != nil {
			t.Fatal(err)
		}
	}
	if !equal(s.A, []int{7}) || len(s.B) != 0 {
		t.Errorf("single element stack was altered: a=%v b=%v", s.A, s.B)
	}
}

func TestApplyUnknownInstruction(t *testing.T) {
	for _, bad := range []string{"", "SA", "sa ", "xx", "ssa", "pc", " ra"} {
		s := New([]int{1, 2})
		if err := s.Apply(bad); err == nil {
			t.Errorf("Apply(%q) should return an error", bad)
		}
	}
}

func TestSequenceFromSubject(t *testing.T) {
	s := New([]int{3, 2, 1, 0})
	for _, instr := range []string{"rra", "pb", "sa", "rra", "pa"} {
		if err := s.Apply(instr); err != nil {
			t.Fatal(err)
		}
	}
	if !s.IsSorted() {
		t.Errorf("expected sorted, got a=%v b=%v", s.A, s.B)
	}
}

func TestIsSorted(t *testing.T) {
	tests := []struct {
		name string
		a, b []int
		want bool
	}{
		{"empty", nil, nil, true},
		{"single", []int{1}, nil, true},
		{"sorted", []int{1, 2, 3}, nil, true},
		{"unsorted", []int{2, 1, 3}, nil, false},
		{"sorted but b not empty", []int{1, 2}, []int{3}, false},
		{"descending", []int{3, 2, 1}, nil, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := New(tt.a)
			s.B = append([]int{}, tt.b...)
			if got := s.IsSorted(); got != tt.want {
				t.Errorf("IsSorted() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestNewAndCloneAreIndependent(t *testing.T) {
	src := []int{1, 2, 3}
	s := New(src)
	s.A[0] = 99
	if src[0] != 1 {
		t.Error("New must copy its input")
	}
	c := s.Clone()
	if err := c.Apply("pb"); err != nil {
		t.Fatal(err)
	}
	if len(s.A) != 3 || len(s.B) != 0 {
		t.Errorf("Clone shares state with the original: a=%v b=%v", s.A, s.B)
	}
}

func TestIsValid(t *testing.T) {
	for _, instr := range Instructions {
		if !IsValid(instr) {
			t.Errorf("IsValid(%q) = false", instr)
		}
	}
	if len(Instructions) != 11 {
		t.Errorf("expected 11 instructions, got %d", len(Instructions))
	}
	if IsValid("nope") {
		t.Error("IsValid(\"nope\") = true")
	}
}

func equal(x, y []int) bool {
	if len(x) == 0 && len(y) == 0 {
		return true
	}
	return reflect.DeepEqual(x, y)
}
