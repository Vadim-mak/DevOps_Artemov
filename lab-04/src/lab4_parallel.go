package main

import (
	"fmt"
	"io"
	"math/big"
	"os"
	"strconv"
	"sync"
)

const count = 10
const maxN = 1000

func fibonacci(n int) *big.Int {
	a, b := big.NewInt(0), big.NewInt(1)
	for i := 0; i < n; i++ {
		a.Add(a, b)
		a, b = b, a
	}
	return a
}

func factorial(n int) *big.Int {
	return new(big.Int).MulRange(1, int64(n))
}

type result struct {
	fib, fact *big.Int
}

func calculate(numbers []int) []result {
	results := make([]result, len(numbers))
	var wg sync.WaitGroup

	for i, n := range numbers {
		if n < 0 || n > maxN {
			continue
		}
		wg.Add(2)
		go func(i, n int) {
			defer wg.Done()
			results[i].fib = fibonacci(n)
		}(i, n)
		go func(i, n int) {
			defer wg.Done()
			results[i].fact = factorial(n)
		}(i, n)
	}
	wg.Wait()
	return results
}

func printResults(out io.Writer, numbers []int) {
	results := calculate(numbers)
	for i, n := range numbers {
		r := results[i]
		if r.fib == nil {
			fmt.Fprintf(out, "%d: вне диапазона 0–%d\n", n, maxN)
			continue
		}
		fmt.Fprintf(out, "F(%d) = %s; %d! = %s\n", n, r.fib, n, r.fact)
	}
}

func readNumbers(in io.Reader) ([]int, error) {
	numbers := make([]int, count)
	for i := range numbers {
		var token string
		if _, err := fmt.Fscan(in, &token); err != nil {
			return nil, fmt.Errorf("не удалось прочитать число № %d: %w", i+1, err)
		}
		n, err := strconv.Atoi(token)
		if err != nil {
			return nil, fmt.Errorf("значение № %d (%q) не является целым числом типа int", i+1, token)
		}
		numbers[i] = n
	}
	return numbers, nil
}

func run(in io.Reader, out io.Writer) error {
	sequence := make([]int, count)
	for i := range sequence {
		sequence[i] = i + 1
	}
	fmt.Fprintln(out, "Задание 1. Числа от 1 до 10")
	printResults(out, sequence)

	fmt.Fprintln(out, "\nЗадание 2. Введите 10 целых чисел через пробел или перевод строки:")
	numbers, err := readNumbers(in)
	if err != nil {
		return err
	}
	printResults(out, numbers)
	return nil
}

func main() {
	if err := run(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
