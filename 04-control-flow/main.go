// Lesson 04: Control flow — if, for, switch
//
// Run:  go run ./04-control-flow
//
// KEY IDEAS
//   - No parentheses around conditions, but braces are ALWAYS required.
//   - `if` and `switch` can have a short init statement: `if v := f(); v > 0 { }`.
//     The variable only lives inside that if/else.
//   - `for` is the ONLY loop keyword. It covers while-loops and infinite loops too.
//   - `switch` cases do NOT fall through by default (no `break` needed).
//   - There is no ternary operator (`a ? b : c`). Use if/else.
package main

import (
	"fmt"
	"math/rand"
)

func main() {
	// ---------- if / else ----------
	n := 7
	if n%2 == 0 {
		fmt.Println(n, "is even")
	} else if n%3 == 0 {
		fmt.Println(n, "is divisible by 3")
	} else {
		fmt.Println(n, "is odd and not divisible by 3")
	}

	// if with an init statement: `roll` only exists inside this if/else chain
	if roll := rand.Intn(6) + 1; roll == 6 {
		fmt.Println("rolled a six!")
	} else {
		fmt.Println("rolled", roll)
	}

	// ---------- for: the 4 shapes ----------
	// 1. classic
	for i := 0; i < 3; i++ {
		fmt.Print("classic:", i, " ")
	}
	fmt.Println()

	// 2. "while" loop
	x := 1
	for x < 100 {
		x *= 3
	}
	fmt.Println("while-style result:", x)

	// 3. infinite loop with break
	tries := 0
	for {
		tries++
		if tries == 4 {
			break
		}
	}
	fmt.Println("broke out after", tries, "tries")

	// 4. range over a collection (index, value)
	fruits := []string{"apple", "banana", "cherry"}
	for i, f := range fruits {
		fmt.Printf("%d:%s ", i, f)
	}
	fmt.Println()
	for _, f := range fruits { // ignore index with _
		_ = f
	}
	for i := range 3 { // Go 1.22+: range over an integer: 0,1,2
		fmt.Print("range-int:", i, " ")
	}
	fmt.Println()

	// continue skips to the next iteration
	for i := 1; i <= 10; i++ {
		if i%2 == 0 {
			continue
		}
		fmt.Print(i, " ")
	}
	fmt.Println("<- odd numbers")

	// Labels let you break/continue an OUTER loop
outer:
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			if i*j == 2 {
				fmt.Println("found i*j==2 at", i, j)
				break outer
			}
		}
	}

	// ---------- switch ----------
	day := "sat"
	switch day {
	case "sat", "sun": // several values in one case
		fmt.Println("weekend")
	case "mon":
		fmt.Println("ugh, monday")
	default:
		fmt.Println("weekday")
	}

	// switch with no expression = cleaner if/else chain
	score := 82
	switch {
	case score >= 90:
		fmt.Println("grade A")
	case score >= 80:
		fmt.Println("grade B")
	default:
		fmt.Println("grade C or lower")
	}

	// fallthrough: explicitly continue into the next case (rarely used)
	switch 1 {
	case 1:
		fmt.Print("one ")
		fallthrough
	case 2:
		fmt.Print("two ")
	case 3:
		fmt.Print("three")
	}
	fmt.Println()

	fizzBuzz(15)
}

func fizzBuzz(limit int) {
	for i := 1; i <= limit; i++ {
		switch {
		case i%15 == 0:
			fmt.Print("FizzBuzz ")
		case i%3 == 0:
			fmt.Print("Fizz ")
		case i%5 == 0:
			fmt.Print("Buzz ")
		default:
			fmt.Print(i, " ")
		}
	}
	fmt.Println()
}

/*
TRY THIS
 1. Try to use `roll` after its if/else. What error do you get?
 2. Write a loop that prints a multiplication table (1..9 x 1..9).
 3. Write a "guess the number" loop: pick rand.Intn(100) and binary-search for it,
    counting the guesses.
 4. Remove `break outer` and use a plain `break`. How does the output change?
 5. Print all prime numbers below 50 using two nested loops and `continue`.
 6. Rewrite the grade switch as an if / else if chain. Which do you find clearer?
*/
