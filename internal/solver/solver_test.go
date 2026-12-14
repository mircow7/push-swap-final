package solver

import (
	"math"
	"math/rand"
	"testing"

	"push-swap/internal/stack"
)

// assertSorts replays ops on nums and fails if the result is not sorted.
func assertSorts(t *testing.T, nums []int, ops []string) {
	t.Helper()
	s := stack.New(nums)
	for _, op := range ops {
		if err := s.Apply(op); err != nil {
			t.Fatalf("solver produced an invalid instruction %q for %v: %v", op, nums, err)
		}
	}
	if !s.IsSorted() {
		t.Fatalf("input %v not sorted by %d instructions: a=%v b=%v", nums, len(ops), s.A, s.B)
	}
}

func permutations(n int) [][]int {
	var result [][]int
	var generate func(current []int, used []bool)
	generate = func(current []int, used []bool) {
		if len(current) == n {
			result = append(result, append([]int(nil), current...))
			return
		}
		for i := 0; i < n; i++ {
			if used[i] {
				continue
			}
			used[i] = true
			generate(append(current, i), used)
			used[i] = false
		}
	}
	generate(nil, make([]bool, n))
	return result
}

func randomList(rng *rand.Rand, n int) []int {
	// Distinct values, including negatives, in random order.
	values := rng.Perm(n * 3)[:n]
	for i := range values {
		values[i] -= n
	}
	return values
}

func TestSolveTrivialInputs(t *testing.T) {
	for _, nums := range [][]int{nil, {}, {42}, {1, 2}, {1, 2, 3, 4, 5}, {-5, 0, 7, 100, 4000}} {
		if ops := Solve(nums); len(ops) != 0 {
			t.Errorf("Solve(%v) = %v, want no instruction", nums, ops)
		}
	}
}

func TestSolveTwoElements(t *testing.T) {
	ops := Solve([]int{2, 1})
	if len(ops) != 1 || ops[0] != "sa" {
		t.Errorf("Solve([2 1]) = %v, want [sa]", ops)
	}
}

func TestSolveAllPermutationsUpToFive(t *testing.T) {
	maxOps := map[int]int{2: 1, 3: 2, 4: 5, 5: 8} // proven optimal worst cases
	for n := 2; n <= 5; n++ {
		for _, p := range permutations(n) {
			ops := Solve(p)
			assertSorts(t, p, ops)
			if len(ops) > maxOps[n] {
				t.Errorf("n=%d: %v needs %d instructions, limit is %d", n, p, len(ops), maxOps[n])
			}
		}
	}
}

func TestSolveSixAndSevenRandomSamples(t *testing.T) {
	rng := rand.New(rand.NewSource(7))
	for _, n := range []int{6, 7} {
		for i := 0; i < 15; i++ {
			nums := randomList(rng, n)
			assertSorts(t, nums, Solve(nums))
		}
	}
}

func TestSolveIsShortestForSmallInputs(t *testing.T) {
	// 3 2 1 can be sorted with sa + rra, and no single instruction does it.
	if ops := Solve([]int{3, 2, 1}); len(ops) != 2 {
		t.Errorf("Solve([3 2 1]) = %v, want 2 instructions", ops)
	}
	// Subject example: 4 67 3 87 23 is sorted in 6 instructions in the subject;
	// the shortest program must be at most that long.
	if ops := Solve([]int{4, 67, 3, 87, 23}); len(ops) > 6 {
		t.Errorf("Solve([4 67 3 87 23]) = %d instructions, want <= 6", len(ops))
	}
}

func TestSolveMediumSizes(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	for _, n := range []int{8, 9, 10, 15, 20, 50} {
		for i := 0; i < 20; i++ {
			nums := randomList(rng, n)
			assertSorts(t, nums, Solve(nums))
		}
	}
}

func TestSolveReversedAndNearlySorted(t *testing.T) {
	for _, n := range []int{8, 10, 100} {
		reversed := make([]int, n)
		for i := range reversed {
			reversed[i] = n - i
		}
		assertSorts(t, reversed, Solve(reversed))

		rotated := make([]int, n)
		for i := range rotated {
			rotated[i] = (i + 3) % n
		}
		assertSorts(t, rotated, Solve(rotated))
	}
}

func TestSolveExtremeValues(t *testing.T) {
	nums := []int{math.MaxInt, math.MinInt, 0, -1, 1, math.MaxInt - 1, math.MinInt + 1, 42, -42}
	assertSorts(t, nums, Solve(nums))
}

func TestSolveDoesNotModifyInput(t *testing.T) {
	nums := []int{5, 3, 9, 1, 7, 2, 8, 6, 4, 10}
	copyOf := append([]int(nil), nums...)
	Solve(nums)
	for i := range nums {
		if nums[i] != copyOf[i] {
			t.Fatalf("Solve modified its input: %v, want %v", nums, copyOf)
		}
	}
}

// The thresholds below are the usual evaluation criteria of the project.
func TestSolveHundredNumbers(t *testing.T) {
	rng := rand.New(rand.NewSource(100))
	worst, total := 0, 0
	const runs = 20
	for i := 0; i < runs; i++ {
		nums := randomList(rng, 100)
		ops := Solve(nums)
		assertSorts(t, nums, ops)
		total += len(ops)
		if len(ops) > worst {
			worst = len(ops)
		}
	}
	t.Logf("100 numbers: average %d, worst %d instructions", total/runs, worst)
	if worst >= 700 {
		t.Errorf("100 numbers: worst case %d instructions, want < 700", worst)
	}
}

func TestSolveFiveHundredNumbers(t *testing.T) {
	rng := rand.New(rand.NewSource(500))
	worst, total := 0, 0
	const runs = 3
	for i := 0; i < runs; i++ {
		nums := randomList(rng, 500)
		ops := Solve(nums)
		assertSorts(t, nums, ops)
		total += len(ops)
		if len(ops) > worst {
			worst = len(ops)
		}
	}
	t.Logf("500 numbers: average %d, worst %d instructions", total/runs, worst)
	if worst >= 5500 {
		t.Errorf("500 numbers: worst case %d instructions, want < 5500", worst)
	}
}

func TestToRanks(t *testing.T) {
	got := toRanks([]int{40, -3, 100, 7})
	want := []int{2, 0, 3, 1}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("toRanks = %v, want %v", got, want)
		}
	}
}

func TestTargets(t *testing.T) {
	b := []int{9, 7, 5, 3, 1} // descending
	tests := []struct {
		value, want int
	}{
		{6, 2},  // largest smaller than 6 is 5, at index 2
		{8, 1},  // 7
		{0, 0},  // smaller than everything: the maximum
		{10, 0}, // larger than everything: the maximum
	}
	for _, tt := range tests {
		if got := targetInB(b, tt.value); got != tt.want {
			t.Errorf("targetInB(%v, %d) = %d, want %d", b, tt.value, got, tt.want)
		}
	}

	a := []int{2, 4, 6, 8} // ascending
	testsA := []struct {
		value, want int
	}{
		{3, 1}, // smallest greater than 3 is 4, at index 1
		{7, 3}, // 8
		{9, 0}, // greater than everything: the minimum
		{1, 0}, // 2
	}
	for _, tt := range testsA {
		if got := targetInA(a, tt.value); got != tt.want {
			t.Errorf("targetInA(%v, %d) = %d, want %d", a, tt.value, got, tt.want)
		}
	}
}

func TestPlanMove(t *testing.T) {
	// Element 1 of 10 and target 2 of 10: rotating both upward costs max(1,2)=2.
	if m := planMove(1, 10, 2, 10); m.cost != 2 || m.kind != bothUp {
		t.Errorf("planMove(1,10,2,10) = %+v, want cost 2 kind bothUp", m)
	}
	// Both near the bottom: reverse rotating both costs max(1,2)=2.
	if m := planMove(9, 10, 8, 10); m.cost != 2 || m.kind != bothDown {
		t.Errorf("planMove(9,10,8,10) = %+v, want cost 2 kind bothDown", m)
	}
	// Source near the top, destination near the bottom: mixed directions.
	if m := planMove(1, 10, 9, 10); m.cost != 2 || m.kind != srcUpDstDown {
		t.Errorf("planMove(1,10,9,10) = %+v, want cost 2 kind srcUpDstDown", m)
	}
	// Already on top: free.
	if m := planMove(0, 5, 0, 0); m.cost != 0 {
		t.Errorf("planMove(0,5,0,0) = %+v, want cost 0", m)
	}
}
