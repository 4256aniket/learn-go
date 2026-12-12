// Lesson 02: Variables, basic types, zero values, conversions
//
// Run:  go run ./02-variables-types
//
// KEY IDEAS
//   - Go is statically typed: every variable has one fixed type, known at compile time.
//   - `var name type = value` is the long form. `name := value` is the short form
//     (type inferred) and only works INSIDE functions.
//   - Every type has a ZERO VALUE. Uninitialised variables are never garbage:
//       numbers -> 0, bool -> false, string -> "", pointers/slices/maps/etc -> nil
//   - There are NO implicit conversions, not even int -> float64. You convert explicitly: float64(x).
//   - Declared-but-unused local variables are a compile error.
package main

import (
	"fmt"
	"math"
	"strconv"
)

// Package-level variables must use `var` (`:=` is not allowed here).
var appName = "learn-go"

func main() {
	// --- Declaring ---
	var a int = 10 // explicit type and value
	var b = 20     // type inferred as int
	var c int      // zero value: 0
	d := 30        // short declaration, most common inside functions

	var x, y = 1, "two" // several at once, different types are fine
	m, n := 3.5, false

	fmt.Println("ints:", a, b, c, d)
	fmt.Println("mixed:", x, y, m, n, appName)

	// Grouped declaration
	var (
		name    string  // ""
		age     int     // 0
		height  float64 // 0
		married bool    // false
	)
	fmt.Printf("zero values: %q %d %v %t\n", name, age, height, married)

	// --- Basic types ---
	//   bool
	//   string                      (immutable, UTF-8 bytes)
	//   int  int8  int16  int32  int64      (int is 64-bit on 64-bit machines)
	//   uint uint8 uint16 uint32 uint64 uintptr
	//   byte  = alias for uint8
	//   rune  = alias for int32 (a Unicode code point)
	//   float32 float64
	//   complex64 complex128
	var by byte = 'A'
	var r rune = '世'
	fmt.Printf("byte %v (%c), rune %v (%c)\n", by, by, r, r)

	// Integer overflow wraps around silently for sized ints.
	var small int8 = 127
	small++
	fmt.Println("int8 127 + 1 =", small)
	fmt.Println("max int64:", math.MaxInt64)

	// Integer division truncates. Use floats for real division.
	fmt.Println("7 / 2 =", 7/2, "  7.0 / 2 =", 7.0/2, "  7 % 2 =", 7%2)

	// --- Conversions: always explicit ---
	i := 42
	f := float64(i) * 1.5
	back := int(f) // truncates toward zero, doesn't round
	fmt.Println("conversions:", i, f, back)

	// int -> string is NOT string(i): that gives the character with code 42 ('*').
	// Use strconv for number <-> text.
	s := strconv.Itoa(i)
	fmt.Println("strconv.Itoa(42) =", s, "| string(rune(42)) =", string(rune(42)))

	parsed, err := strconv.Atoi("123")
	fmt.Println("Atoi(\"123\") =", parsed, err)
	_, err = strconv.Atoi("12abc")
	fmt.Println("Atoi(\"12abc\") error:", err)

	fl, _ := strconv.ParseFloat("3.25", 64) // _ is the blank identifier: "ignore this value"
	fmt.Println("ParseFloat:", fl)

	// --- Shadowing: a := in an inner block creates a NEW variable ---
	count := 1
	if true {
		count := 99 // different variable! the outer one is untouched
		_ = count
	}
	fmt.Println("count after block:", count)

	// Type of a value at runtime
	fmt.Printf("types: %T %T %T %T\n", 1, 1.0, 'a', "a")
}

/*
TRY THIS
 1. Declare `var z int` and never use it. Read the error. Then use `_ = z`.
 2. Try `var total float64 = a + 1.5` where a is an int. Fix it with a conversion.
 3. Make a uint8 holding 0 and subtract 1. What do you get and why?
 4. Use := at package level (outside main). What does the compiler say?
 5. Parse "true" with strconv.ParseBool and "ff" in base 16 with strconv.ParseInt.
 6. Print math.MaxInt8, math.MinInt8 and math.MaxUint32.
*/
