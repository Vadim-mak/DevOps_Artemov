package main

import (
	"fmt"
	"lab3/structures"
)

func demonstrate(label string, c structures.IntContainer) error {
	fmt.Printf("\n%s\n", label)
	for _, value := range []int{10, 20, 30} {
		c.Add(value)
	}
	fmt.Println("Добавлены элементы: 10, 20, 30")
	first, err := c.Peek()
	if err != nil {
		return err
	}
	fmt.Printf("Просмотр: %d\n", first)
	fmt.Print("Порядок извлечения:")
	for !c.IsEmpty() {
		value, err := c.Take()
		if err != nil {
			return err
		}
		fmt.Printf(" %d", value)
	}
	fmt.Println()
	_, err = c.Take()
	fmt.Printf("Извлечение из пустой структуры: %v\n", err)
	return nil
}

func main() {
	fmt.Println("Лабораторная работа № 3. Очередь и стек")
	if err := demonstrate("Очередь (FIFO)", &structures.Queue{}); err != nil {
		panic(err)
	}
	if err := demonstrate("Стек (LIFO)", &structures.Stack{}); err != nil {
		panic(err)
	}
}
