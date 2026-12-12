// Lesson 03: Constants and iota
//
// Run:  go run ./03-constants-iota
//
// KEY IDEAS
//   - `const` values are fixed at compile time: numbers, strings, bools (and runes).
//   - Untyped constants are "ideal" numbers with very high precision. They take on
//     a type only when used, so `const big = 1 << 100` is fine as long as you
//     only use it where it fits.
//   - `iota` is a counter that starts at 0 in each const block and goes up by 1
//     per line. It's Go's way to build enums.
package main

import "fmt"

const Pi = 3.14159       // untyped float constant
const Greeting = "hello" // untyped string constant

const (
	KB = 1 << (10 * (iota + 1)) // iota=0 -> 1<<10
	MB                          // iota=1 -> 1<<20 (the expression repeats)
	GB                          // iota=2 -> 1<<30
)

// A typed enum: a new named type + constants of that type.
type Weekday int

const (
	Sunday Weekday = iota // 0
	Monday                // 1
	Tuesday               // 2
	Wednesday
	Thursday
	Friday
	Saturday
)

// Giving the type a String() method makes fmt print names instead of numbers.
// (This uses an interface called fmt.Stringer — see lesson 11.)
func (d Weekday) String() string {
	names := [...]string{"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"}
	if d < 0 || int(d) >= len(names) {
		return fmt.Sprintf("Weekday(%d)", int(d))
	}
	return names[d]
}

func (d Weekday) IsWeekend() bool { return d == Saturday || d == Sunday }

// Skipping values and bit flags
type Permission uint8

const (
	Read    Permission = 1 << iota // 1  (binary 001)
	Write                          // 2  (binary 010)
	Execute                        // 4  (binary 100)
)

type LogLevel int

const (
	_     LogLevel = iota // skip 0 so the zero value means "unset"
	Debug                 // 1
	Info                  // 2
	Warn                  // 3
	Error                 // 4
)

func main() {
	fmt.Println(Pi, Greeting)

	// Untyped constants adapt to the context:
	var f32 float32 = Pi
	var f64 float64 = Pi
	fmt.Printf("%T %v | %T %v\n", f32, f32, f64, f64)

	const huge = 1 << 100            // fine: it's never stored in a variable
	fmt.Println("huge >> 98 =", huge>>98) // 4, computed at compile time

	fmt.Println("KB MB GB:", KB, MB, GB)

	today := Wednesday
	fmt.Println("today:", today, "| number:", int(today), "| weekend?", today.IsWeekend())
	fmt.Println("Saturday weekend?", Saturday.IsWeekend())
	fmt.Println("out of range:", Weekday(10))

	// Bit flags: combine with |, test with &
	perms := Read | Write
	fmt.Printf("perms=%03b  canWrite=%t  canExec=%t\n", perms, perms&Write != 0, perms&Execute != 0)
	perms |= Execute  // add a flag
	perms &^= Write   // remove a flag (AND NOT)
	fmt.Printf("after: %03b\n", perms)

	fmt.Println("log levels:", Debug, Info, Warn, Error)
}

/*
TRY THIS
 1. Try `Pi = 3` inside main. What does the compiler say?
 2. Add TB after GB. Predict its value before running.
 3. Delete the String() method on Weekday. How does `today` print now?
 4. Write a String() method for LogLevel that prints "DEBUG", "INFO", ...
 5. Try `var i int8 = huge`. Why does it fail at compile time and not at runtime?
 6. Make a Size enum (Small, Medium, Large) starting at 1 instead of 0.
*/
