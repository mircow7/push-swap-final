// Package solver computes a short list of push-swap instructions that sorts
// a list of distinct integers.
//
// Two strategies are used:
//
//   - up to bruteForceLimit values, a breadth-first search over every
//     reachable (a, b) configuration returns a provably shortest program;
//   - above that, a greedy "cheapest move" algorithm is used: values are
//     pushed to b (kept in descending order), the three last ones are sorted
//     in a, then values are pushed back to a (kept in ascending order). At
//     each step the element whose move costs the fewest instructions is
//     chosen, and rr / rrr are used whenever both stacks rotate in the same
//     direction.
//
// The solver works on ranks (0..n-1) instead of raw values: the instructions
// that sort a list only depend on the relative order of its elements.
package solver

import (
	"sort"

	"push-swap/internal/stack"
)

// bruteForceLimit is the largest input size solved with the exhaustive
// search. The search space grows like n! * (n+1), so 7 stays instantaneous.
const bruteForceLimit = 7

// Solve returns the instructions that sort nums in ascending order (smallest
// at the top of stack a), nums[0] being the top. The values must be distinct
// (this is guaranteed by parser.Parse). It returns nil if nums is already
// sorted or has fewer than two elements.
func Solve(nums []int) []string {
	if len(nums) < 2 {
		return nil
	}
	ranks := toRanks(nums)
	if isSorted(ranks) {
		return nil
	}
	if len(ranks) <= bruteForceLimit {
		return bruteForce(ranks)
	}
	sv := &solver{s: stack.New(ranks)}
	sv.sortAll()
	return sv.ops
}

// toRanks replaces every value by its position in the sorted list of values.
func toRanks(nums []int) []int {
	sorted := make([]int, len(nums))
	copy(sorted, nums)
	sort.Ints(sorted)

	rank := make(map[int]int, len(sorted))
	for i, v := range sorted {
		rank[v] = i
	}

	ranks := make([]int, len(nums))
	for i, v := range nums {
		ranks[i] = rank[v]
	}
	return ranks
}

func isSorted(x []int) bool {
	for i := 1; i < len(x); i++ {
		if x[i-1] > x[i] {
			return false
		}
	}
	return true
}

// ---------------------------------------------------------------------------
// Exhaustive search for small inputs
// ---------------------------------------------------------------------------

type searchNode struct {
	parent string
	op     string
}

// stateKey encodes the content of both stacks as a string usable as a map key.
// Ranks are below 255 for the sizes handled here, 255 separates a from b.
func stateKey(s *stack.Stack) string {
	buf := make([]byte, 0, len(s.A)+len(s.B)+1)
	for _, v := range s.A {
		buf = append(buf, byte(v))
	}
	buf = append(buf, 255)
	for _, v := range s.B {
		buf = append(buf, byte(v))
	}
	return string(buf)
}

// bruteForce runs a breadth-first search from the initial state until the
// sorted state is reached. Since every instruction costs 1, the first path
// found is a shortest one.
func bruteForce(ranks []int) []string {
	start := stack.New(ranks)
	startKey := stateKey(start)

	goal := make([]int, len(ranks))
	for i := range goal {
		goal[i] = i
	}
	goalKey := stateKey(stack.New(goal))

	if startKey == goalKey {
		return nil
	}

	parents := map[string]searchNode{startKey: {}}
	queue := []*stack.Stack{start}

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		currentKey := stateKey(current)

		for _, op := range stack.Instructions {
			next := current.Clone()
			_ = next.Apply(op) // op comes from stack.Instructions: always valid
			key := stateKey(next)
			if _, seen := parents[key]; seen {
				continue
			}
			parents[key] = searchNode{parent: currentKey, op: op}
			if key == goalKey {
				return rebuildPath(parents, startKey, goalKey)
			}
			queue = append(queue, next)
		}
	}
	return nil // unreachable: every permutation can be sorted
}

func rebuildPath(parents map[string]searchNode, startKey, goalKey string) []string {
	var path []string
	for key := goalKey; key != startKey; {
		node := parents[key]
		path = append(path, node.op)
		key = node.parent
	}
	for i, j := 0, len(path)-1; i < j; i, j = i+1, j-1 {
		path[i], path[j] = path[j], path[i]
	}
	return path
}

// ---------------------------------------------------------------------------
// Cheapest-move algorithm for larger inputs
// ---------------------------------------------------------------------------

// The four ways of bringing an element (in the source stack) and its target
// (in the destination stack) to the top of their stacks.
const (
	bothUp       = iota // rotate both stacks upward (rr, then ra/rb)
	bothDown            // rotate both stacks downward (rrr, then rra/rrb)
	srcUpDstDown        // source upward, destination downward
	srcDownDstUp        // source downward, destination upward
)

// rotation names the instructions used to rotate the source and destination
// stacks of a transfer.
type rotation struct {
	srcUp, srcDown, dstUp, dstDown string
}

var (
	aToB = rotation{srcUp: "ra", srcDown: "rra", dstUp: "rb", dstDown: "rrb"}
	bToA = rotation{srcUp: "rb", srcDown: "rrb", dstUp: "ra", dstDown: "rra"}
)

// move describes the cheapest way to transfer one element: its index in the
// source stack, the index of its target in the destination stack, the
// rotation strategy and the resulting number of rotation instructions.
type move struct {
	cost, kind, src, dst int
}

type solver struct {
	s   *stack.Stack
	ops []string
}

// exec applies op times times and records it.
func (sv *solver) exec(op string, times int) {
	for i := 0; i < times; i++ {
		_ = sv.s.Apply(op) // op is always a valid instruction name
		sv.ops = append(sv.ops, op)
	}
}

func (sv *solver) sortAll() {
	// Phase 1: push to b, keeping it in descending order, until 3 remain in a.
	for len(sv.s.A) > 3 {
		srcLen, dstLen := len(sv.s.A), len(sv.s.B)
		best := move{cost: -1}
		for i, v := range sv.s.A {
			m := planMove(i, srcLen, targetInB(sv.s.B, v), dstLen)
			if best.cost < 0 || m.cost < best.cost {
				best = m
			}
		}
		sv.execute(best, srcLen, dstLen, aToB)
		sv.exec("pb", 1)
	}

	// Phase 2: the three remaining elements of a.
	sv.sortThree()

	// Phase 3: push everything back to a, keeping it in ascending order.
	for len(sv.s.B) > 0 {
		srcLen, dstLen := len(sv.s.B), len(sv.s.A)
		best := move{cost: -1}
		for i, v := range sv.s.B {
			m := planMove(i, srcLen, targetInA(sv.s.A, v), dstLen)
			if best.cost < 0 || m.cost < best.cost {
				best = m
			}
		}
		sv.execute(best, srcLen, dstLen, bToA)
		sv.exec("pa", 1)
	}

	// Phase 4: the stack is sorted but may be rotated: bring 0 to the top.
	i := indexOf(sv.s.A, 0)
	if i <= len(sv.s.A)-i {
		sv.exec("ra", i)
	} else {
		sv.exec("rra", len(sv.s.A)-i)
	}
}

// sortThree sorts a stack a of exactly three elements.
func (sv *solver) sortThree() {
	x, y, z := sv.s.A[0], sv.s.A[1], sv.s.A[2]
	switch {
	case x < y && y < z: // already sorted
	case x < z && z < y: // 0 2 1
		sv.exec("rra", 1)
		sv.exec("sa", 1)
	case y < x && x < z: // 1 0 2
		sv.exec("sa", 1)
	case y < z && z < x: // 2 0 1
		sv.exec("ra", 1)
	case z < x && x < y: // 1 2 0
		sv.exec("rra", 1)
	default: // 2 1 0
		sv.exec("sa", 1)
		sv.exec("rra", 1)
	}
}

// targetInB returns the index in b (sorted in descending order, cyclically)
// of the element that must end up right below value once it is pushed: the
// largest element smaller than value, or the maximum if there is none.
func targetInB(b []int, value int) int {
	if len(b) == 0 {
		return 0
	}
	target, maxIdx := -1, 0
	for i, v := range b {
		if v > b[maxIdx] {
			maxIdx = i
		}
		if v < value && (target == -1 || v > b[target]) {
			target = i
		}
	}
	if target == -1 {
		return maxIdx
	}
	return target
}

// targetInA returns the index in a (sorted in ascending order, cyclically) of
// the element that must end up right below value once it is pushed: the
// smallest element greater than value, or the minimum if there is none.
func targetInA(a []int, value int) int {
	target, minIdx := -1, 0
	for i, v := range a {
		if v < a[minIdx] {
			minIdx = i
		}
		if v > value && (target == -1 || v < a[target]) {
			target = i
		}
	}
	if target == -1 {
		return minIdx
	}
	return target
}

// reverseCost is the number of reverse rotations needed to bring the element
// at index to the top of a stack of the given length.
func reverseCost(index, length int) int {
	if length == 0 || index == 0 {
		return 0
	}
	return length - index
}

// planMove chooses the cheapest of the four rotation strategies for an
// element at index src (source stack of length srcLen) whose target is at
// index dst (destination stack of length dstLen). Combined rotations (rr,
// rrr) count once for both stacks.
func planMove(src, srcLen, dst, dstLen int) move {
	srcDown := reverseCost(src, srcLen)
	dstDown := reverseCost(dst, dstLen)
	costs := [4]int{
		bothUp:       maxInt(src, dst),
		bothDown:     maxInt(srcDown, dstDown),
		srcUpDstDown: src + dstDown,
		srcDownDstUp: srcDown + dst,
	}

	best := move{cost: costs[0], kind: bothUp, src: src, dst: dst}
	for kind := 1; kind < len(costs); kind++ {
		if costs[kind] < best.cost {
			best.cost = costs[kind]
			best.kind = kind
		}
	}
	return best
}

// execute performs the rotations of m, using r to name the instructions.
func (sv *solver) execute(m move, srcLen, dstLen int, r rotation) {
	srcDown := reverseCost(m.src, srcLen)
	dstDown := reverseCost(m.dst, dstLen)

	switch m.kind {
	case bothUp:
		common := minInt(m.src, m.dst)
		sv.exec("rr", common)
		sv.exec(r.srcUp, m.src-common)
		sv.exec(r.dstUp, m.dst-common)
	case bothDown:
		common := minInt(srcDown, dstDown)
		sv.exec("rrr", common)
		sv.exec(r.srcDown, srcDown-common)
		sv.exec(r.dstDown, dstDown-common)
	case srcUpDstDown:
		sv.exec(r.srcUp, m.src)
		sv.exec(r.dstDown, dstDown)
	case srcDownDstUp:
		sv.exec(r.srcDown, srcDown)
		sv.exec(r.dstUp, m.dst)
	}
}

func indexOf(x []int, value int) int {
	for i, v := range x {
		if v == value {
			return i
		}
	}
	return -1
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
