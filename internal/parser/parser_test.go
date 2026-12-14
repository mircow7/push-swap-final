package parser

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

func TestParseValid(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want []int
	}{
		{"no argument", nil, nil},
		{"empty string", []string{""}, nil},
		{"only spaces", []string{"   "}, nil},
		{"one quoted argument", []string{"2 1 3 6 5 8"}, []int{2, 1, 3, 6, 5, 8}},
		{"separate arguments", []string{"3", "2", "1"}, []int{3, 2, 1}},
		{"mixed forms", []string{"4 5", "6", " 7  8 "}, []int{4, 5, 6, 7, 8}},
		{"negative and zero", []string{"-1 0 1"}, []int{-1, 0, 1}},
		{"plus sign", []string{"+5 3"}, []int{5, 3}},
		{"event record ids", []string{"48213 48209 48215 48210 48212 48211"},
			[]int{48213, 48209, 48215, 48210, 48212, 48211}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse(tt.args)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(got) == 0 && len(tt.want) == 0 {
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Parse(%q) = %v, want %v", tt.args, got, tt.want)
			}
		})
	}
}

func TestParseErrors(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want error
	}{
		{"letters", []string{"0 one 2 3"}, ErrNotInteger},
		{"separate bad argument", []string{"1", "x", "3"}, ErrNotInteger},
		{"float", []string{"1 2.5"}, ErrNotInteger},
		{"only a sign", []string{"1 -"}, ErrNotInteger},
		{"hex", []string{"0x10"}, ErrNotInteger},
		{"overflow", []string{"99999999999999999999999"}, ErrNotInteger},
		{"duplicate in one argument", []string{"48213 48209 48215 48209 48212"}, ErrDuplicate},
		{"duplicate across arguments", []string{"1", "2", "1"}, ErrDuplicate},
		{"zero and negative zero", []string{"0 -0"}, ErrDuplicate},
		{"plus sign duplicate", []string{"5 +5"}, ErrDuplicate},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse(tt.args)
			if !errors.Is(err, tt.want) {
				t.Errorf("Parse(%q) error = %v, want %v", tt.args, err, tt.want)
			}
			if got != nil {
				t.Errorf("Parse(%q) = %v, want nil on error", tt.args, got)
			}
		})
	}
}

func TestParseInstructionsValid(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []string
	}{
		{"empty input", "", nil},
		{"only blank lines", "\n\n", nil},
		{"simple", "rra\npb\nsa\nrra\npa\n", []string{"rra", "pb", "sa", "rra", "pa"}},
		{"no trailing newline", "sa\nra", []string{"sa", "ra"}},
		{"echo -e style trailing blank line", "rra\npb\nsa\n\n", []string{"rra", "pb", "sa"}},
		{"windows line endings", "sa\r\npb\r\n", []string{"sa", "pb"}},
		{"all instructions", "sa\nsb\nss\npa\npb\nra\nrb\nrr\nrra\nrrb\nrrr\n",
			[]string{"sa", "sb", "ss", "pa", "pb", "ra", "rb", "rr", "rra", "rrb", "rrr"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseInstructions(strings.NewReader(tt.input))
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(got) == 0 && len(tt.want) == 0 {
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestParseInstructionsErrors(t *testing.T) {
	for _, input := range []string{
		"xx\n",
		"sa\nSA\n",
		"sa \n",
		" sa\n",
		"sa pb\n",
		"rrra\n",
		"sa\nunknown\nra\n",
	} {
		got, err := ParseInstructions(strings.NewReader(input))
		if !errors.Is(err, ErrBadInstruction) {
			t.Errorf("input %q: error = %v, want ErrBadInstruction", input, err)
		}
		if got != nil {
			t.Errorf("input %q: got %v, want nil on error", input, got)
		}
	}
}
