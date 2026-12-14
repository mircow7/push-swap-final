#!/usr/bin/env bash
# End-to-end checks of the two binaries, built beforehand with `make build`.
# Usage (from the project root): ./scripts/e2e.sh
cd "$(dirname "$0")/.." || exit 1

fail=0

check() { # description, expected, actual
	if [ "$2" = "$3" ]; then
		echo "PASS  $1"
	else
		echo "FAIL  $1 (expected '$2', got '$3')"
		fail=1
	fi
}

# --- push-swap -------------------------------------------------------------
check "push-swap without argument prints nothing" "" "$(./push-swap)"
check "push-swap sorted input prints nothing" "" "$(./push-swap "1 2 3")"
check "push-swap non-integer -> Error" "Error" "$(./push-swap "0 one 2 3" 2>&1 >/dev/null)"
check "push-swap duplicate -> Error" "Error" "$(./push-swap "48213 48209 48215 48209 48212" 2>&1 >/dev/null)"
check "push-swap error prints nothing on stdout" "" "$(./push-swap "1 1" 2>/dev/null)"

ARG="4 67 3 87 23"
check "push-swap '$ARG' is sorted by checker" "OK" "$(./push-swap "$ARG" | ./checker "$ARG")"
check "push-swap '$ARG' uses at most 6 instructions" "1" "$([ "$(./push-swap "$ARG" | wc -l)" -le 6 ] && echo 1 || echo 0)"

ARG="48213 48209 48215 48210 48212 48211"
check "forensic example is sorted by checker" "OK" "$(./push-swap "$ARG" | ./checker "$ARG")"

ARG="3 2 1"
check "3 elements need 2 instructions" "2" "$(./push-swap "$ARG" | wc -l | tr -d ' ')"

# Random lists of several sizes (needs shuf).
for n in 5 10 100 500; do
	ARG=$(shuf -i 1-100000 -n "$n" | tr '\n' ' ')
	count=$(./push-swap "$ARG" | wc -l | tr -d ' ')
	check "random list of $n sorted ($count instructions)" "OK" "$(./push-swap "$ARG" | ./checker "$ARG")"
done

# --- checker ---------------------------------------------------------------
check "checker without argument prints nothing" "" "$(./checker </dev/null)"
check "checker OK" "OK" "$(printf 'rra\npb\nsa\nrra\npa\n' | ./checker "3 2 1 0")"
check "checker OK with echo -e trailing blank line" "OK" "$(echo -e "rra\npb\nsa\nrra\npa\n" | ./checker "3 2 1 0")"
check "checker KO (not sorted)" "KO" "$(printf 'sa\nrra\npb\n' | ./checker "3 2 1 0")"
check "checker KO (b not empty)" "KO" "$(printf 'pb\n' | ./checker "1 2 3")"
check "checker OK (nothing to do)" "OK" "$(printf '' | ./checker "1 2 3")"
check "checker non-integer -> Error" "Error" "$(echo -e 'rra\npb\nsa\n' | ./checker "3 2 one 0" 2>&1 >/dev/null)"
check "checker duplicate -> Error" "Error" "$(printf 'sa\n' | ./checker "1 2 1" 2>&1 >/dev/null)"
check "checker unknown instruction -> Error" "Error" "$(printf 'sa\nfoo\n' | ./checker "2 1" 2>&1 >/dev/null)"
check "checker badly formatted instruction -> Error" "Error" "$(printf 'sa \n' | ./checker "2 1" 2>&1 >/dev/null)"
check "checker error prints nothing on stdout" "" "$(printf 'foo\n' | ./checker "2 1" 2>/dev/null)"

if [ "$fail" -eq 0 ]; then
	echo "All end-to-end checks passed."
else
	echo "Some end-to-end checks failed."
fi
exit "$fail"
