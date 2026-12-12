// Lesson 05: Functions
//
// Run:  go run ./05-functions
//
// KEY IDEAS
//   - Syntax: func name(param type, ...) returnType { ... }
//   - Functions can return MULTIPLE values. The idiom is (result, error).
//   - Arguments are passed BY VALUE (a copy). To let a function modify the
//     caller's variable, pass a pointer (lesson 10).
//   - Functions are values: store them in variables, pass them, return them.
//   - Closures: an inner function can capture and keep using outer variables.
//   - No default arguments and no overloading (each name is one function).
package main

import (
	"errors"
	"fmt"
	"sort"
	"strings"
)

// Simple function
func add(a int, b int) int {
	return a + b
}

// Consecutive params of the same type can share it
func multiply(a, b int) int { return a * b }

// Multiple return values
func divmod(a, b int) (int, int) {
	return a / b, a % b
}

// The (value, error) idiom
func safeDivide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("cannot divide by zero")
	}
	return a / b, nil // nil error = success
}

// Named return values: they start at their zero value; a bare `return` returns them.
// Good for short functions and for documentation; avoid bare returns in long ones.
func stats(nums []int) (min, max int, avg float64) {
	if len(nums) == 0 {
		return // returns 0, 0, 0
	}
	min, max = nums[0], nums[0]
	sum := 0
	for _, n := range nums {
		if n < min {
			min = n
		}
		if n > max {
			max = n
		}
		sum += n
	}
	avg = float64(sum) / float64(len(nums))
	return
}

// Variadic: any number of args, received as a slice
func sum(nums ...int) int {
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}

// Function as a parameter (higher-order function)
func apply(nums []int, f func(int) int) []int {
	out := make([]int, 0, len(nums))
	for _, n := range nums {
		out = append(out, f(n))
	}
	return out
}

// Function returning a function: a closure that remembers `count`
func makeCounter() func() int {
	count := 0
	return func() int {
		count++ // count survives between calls: it was captured
		return count
	}
}

// Closures capturing a parameter
func multiplier(factor int) func(int) int {
	return func(x int) int { return x * factor }
}

// A function type gives a name to a signature
type Op func(a, b int) int

// Recursion
func factorial(n int) int {
	if n <= 1 {
		return 1
	}
	return n * factorial(n-1)
}

// Pass by value: this changes only the local copy
func tryToChange(x int) { x = 1000 }

func main() {
	fmt.Println("add:", add(2, 3), "multiply:", multiply(4, 5))

	q, r := divmod(17, 5)
	fmt.Println("17 divmod 5 =", q, r)

	if res, err := safeDivide(10, 0); err != nil {
		fmt.Println("error:", err)
	} else {
		fmt.Println("result:", res)
	}
	res, _ := safeDivide(10, 4) // ignore the error (only when you're sure!)
	fmt.Println("10/4 =", res)

	lo, hi, avg := stats([]int{4, 8, 15, 16, 23, 42})
	fmt.Printf("min=%d max=%d avg=%.2f\n", lo, hi, avg)

	fmt.Println("sum():", sum(), " sum(1,2,3):", sum(1, 2, 3))
	nums := []int{10, 20, 30}
	fmt.Println("sum(nums...):", sum(nums...)) // spread a slice into variadic args

	// Anonymous functions
	square := func(x int) int { return x * x }
	fmt.Println("squares:", apply([]int{1, 2, 3, 4}, square))
	fmt.Println("triples:", apply([]int{1, 2, 3, 4}, multiplier(3)))

	// Immediately invoked
	func(msg string) { fmt.Println("IIFE says:", msg) }("hi")

	c1 := makeCounter()
	c2 := makeCounter()
	fmt.Println("counter1:", c1(), c1(), c1())
	fmt.Println("counter2:", c2()) // independent: has its own `count`

	ops := map[string]Op{
		"+": func(a, b int) int { return a + b },
		"-": func(a, b int) int { return a - b },
		"*": multiply, // a named function fits too: same signature
	}
	for _, sym := range []string{"+", "-", "*"} {
		fmt.Printf("7 %s 3 = %d\n", sym, ops[sym](7, 3))
	}

	fmt.Println("5! =", factorial(5))

	v := 1
	tryToChange(v)
	fmt.Println("v after tryToChange:", v, "(unchanged: Go passes copies)")

	// Real-world use: the standard library takes functions as arguments
	words := []string{"banana", "Kiwi", "apple", "Cherry"}
	sort.Slice(words, func(i, j int) bool {
		return strings.ToLower(words[i]) < strings.ToLower(words[j])
	})
	fmt.Println("sorted case-insensitively:", words)
}

/*
TRY THIS
 1. Write `func filter(nums []int, keep func(int) bool) []int` and use it to keep evens.
 2. Write `func reduce(nums []int, start int, f func(acc, n int) int) int` and
    use it to compute a sum and a product.
 3. Add a "/" entry to the ops map. What happens on 7 / 0? (A runtime panic.)
 4. Make makeCounter take a `step int` argument.
 5. Write fibonacci recursively, then as a closure that returns the next number each call.
 6. Call divmod and keep only the remainder using `_`.
*/
