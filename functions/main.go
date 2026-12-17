package main

import (
	"fmt"
	"slices"
)

func main() {
	fmt.Println("hello")

	ans1 := one(1, 2)
	fmt.Println("ans1-", ans1)

	func1 := func(a, b int) int {
		return a + b
	}
	ans2 := two(func1, 1, 2)
	fmt.Println("ans2-", ans2)

	ans3 := area(value(1, 2))
	fmt.Println("ans3-", ans3)

	// empty function var is always nil
	var nilFunc func(a int) int
	fmt.Println(nilFunc == nil)

	a := 1
	fmt.Println(a)
	ans4 := three(&a)
	fmt.Println("ans4", ans4)
	fmt.Println(a)

	t := T{name: 9, values: []int{1, 2}}
	fmt.Println(t)
	four(t)
	fmt.Println(t)
}

// normal function
func one(a, b int) int {
	return a + b
}

// typefunction

type Binary func(a, b int) int

func two(op Binary, a, b int) int {
	return op(a, b)
}

// multivalue

func value(a, b int) (int, int) {
	return a + 1, b + 1
}

func area(a, b int) int {
	return a * b
}

// pointer to a function

func three(a *int) int {
	*a = *a + 1
	b := *a
	return b
}

// struct value in functions

type T struct {
	name   int
	values []int
}

func four(team T) {
	team.name = 1
	// team.values = slices.Clone(team.values)  // deep copy
	team.values[0] = 9 // shallow copy
}
