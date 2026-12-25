package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestCalculations(t *testing.T) {
	for _, tc := range []struct {
		n         int
		fib, fact string
	}{
		{0, "0", "1"},
		{1, "1", "1"},
		{2, "1", "2"},
		{10, "55", "3628800"},
		{25, "75025", "15511210043330985984000000"},
	} {
		if f, g := fibonacci(tc.n).String(), factorial(tc.n).String(); f != tc.fib || g != tc.fact {
			t.Errorf("n=%d: F=%s, n!=%s; want F=%s, n!=%s", tc.n, f, g, tc.fib, tc.fact)
		}
	}
}

func TestConcurrentResults(t *testing.T) {
	results := calculate([]int{5, -2, 0, 5, maxN + 1, 4})
	if results[0].fib.String() != "5" || results[0].fact.String() != "120" ||
		results[2].fib.String() != "0" || results[2].fact.String() != "1" ||
		results[3].fact.String() != "120" || results[5].fact.String() != "24" {
		t.Fatalf("unexpected results: %+v", results)
	}
	for _, i := range []int{1, 4} {
		if results[i].fib != nil || results[i].fact != nil {
			t.Errorf("out-of-range input at index %d was computed", i)
		}
	}
}

func TestRun(t *testing.T) {
	var out bytes.Buffer
	if err := run(strings.NewReader("10 0 7 3 2 -1 8 4 9 5\n"), &out); err != nil {
		t.Fatal(err)
	}
	first, second, ok := strings.Cut(out.String(), "Задание 2.")
	if !ok || strings.Count(first, "F(") != 10 || strings.Count(second, "F(") != 9 ||
		!strings.Contains(first, "F(10) = 55; 10! = 3628800") ||
		!strings.Contains(second, "F(0) = 0; 0! = 1") ||
		!strings.Contains(second, "-1: вне диапазона 0–1000") ||
		!strings.HasSuffix(second, "F(5) = 5; 5! = 120\n") {
		t.Fatalf("unexpected output:\n%s", out.String())
	}
}

func TestBadInput(t *testing.T) {
	for _, input := range []string{"1 2", "1 текст"} {
		var out bytes.Buffer
		if err := run(strings.NewReader(input), &out); err == nil {
			t.Errorf("expected input error for %q", input)
		}
	}
}
