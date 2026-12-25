package structures

import (
	"errors"
	"testing"
)

func checkOrder(t *testing.T, c IntContainer, expected []int) {
	t.Helper()
	for _, value := range []int{10, 20, 30} {
		c.Add(value)
	}
	for _, want := range expected {
		for i := 0; i < 2; i++ {
			if got, err := c.Peek(); err != nil || got != want {
				t.Fatalf("Peek() = (%d, %v); want (%d, nil)", got, err, want)
			}
		}
		if got, err := c.Take(); err != nil || got != want {
			t.Fatalf("Take() = (%d, %v); want (%d, nil)", got, err, want)
		}
	}
	if !c.IsEmpty() {
		t.Fatal("container must be empty")
	}
}

func TestQueueFIFO(t *testing.T) {
	checkOrder(t, &Queue{}, []int{10, 20, 30})
}

func TestStackLIFO(t *testing.T) {
	checkOrder(t, &Stack{}, []int{30, 20, 10})
}

func TestEmptyContainers(t *testing.T) {
	for name, c := range map[string]IntContainer{"queue": &Queue{}, "stack": &Stack{}} {
		t.Run(name, func(t *testing.T) {
			if _, err := c.Peek(); !errors.Is(err, ErrEmpty) {
				t.Fatalf("Peek() error = %v; want %v", err, ErrEmpty)
			}
			if _, err := c.Take(); !errors.Is(err, ErrEmpty) {
				t.Fatalf("Take() error = %v; want %v", err, ErrEmpty)
			}
			c.Add(0)
			if got, err := c.Take(); err != nil || got != 0 {
				t.Fatalf("Take() after Add(0) = (%d, %v); want (0, nil)", got, err)
			}
		})
	}
}
