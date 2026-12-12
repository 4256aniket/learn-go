// Lesson 01: Hello, packages, and program structure
//
// Run:  go run ./01-hello-packages
//
// KEY IDEAS
//   - Every Go file starts with a `package` clause.
//   - `package main` + `func main()` = an executable program. Execution starts at main().
//   - Any other package name (e.g. `package greet`) is a library that others import.
//   - `import` brings in other packages. Unused imports are a COMPILE ERROR, not a warning.
//   - Names starting with an Uppercase letter are exported (public): fmt.Println.
//     lowercase names are private to their package.
//   - Go has no semicolons in practice (the compiler inserts them), and an opening
//     brace `{` must be on the same line as the statement.
package main

import (
	"fmt"     // formatted I/O: printing and string formatting
	"os"      // operating system things: args, env, exit codes
	"strings" // string helpers
)

// init() runs automatically before main(). A package can have several.
// Use it sparingly, e.g. for setting up package-level state.
func init() {
	fmt.Println("[init] runs before main")
}

func main() {
	fmt.Println("Hello, Go!")

	// Print vs Println vs Printf
	fmt.Print("Print does not add a newline. ")
	fmt.Print("See?\n")
	fmt.Println("Println adds spaces between args", 42, true)
	fmt.Printf("Printf uses verbs: %s is %d years old\n", "Gopher", 16)

	// The most useful Printf verbs:
	//   %v  any value in default format     %+v  struct with field names
	//   %T  the type of the value           %q   quoted string
	//   %d  integer   %f float   %.2f 2 decimals   %t bool   %x hex
	type point struct{ X, Y int }
	p := point{1, 2}
	fmt.Printf("%%v=%v  %%+v=%+v  %%T=%T  %%q=%q\n", p, p, p, "hi")

	// Sprintf returns a string instead of printing it.
	msg := fmt.Sprintf("%05.1f|%-6s|%6s|", 3.14159, "left", "right")
	fmt.Println(msg)

	// Command-line arguments. os.Args[0] is the program itself.
	// Try:  go run ./01-hello-packages alice bob
	if len(os.Args) > 1 {
		fmt.Println("Hello,", strings.Join(os.Args[1:], " and "))
	} else {
		fmt.Println("(no args given — try: go run ./01-hello-packages alice bob)")
	}
}

/*
TRY THIS
 1. Add `import "math"` without using it. Read the compiler error. Then print math.Pi.
 2. Move the `{` after `func main()` to the next line. What error do you get?
 3. Try calling fmt.println (lowercase). Why does it fail? (Hint: exported names.)
 4. Add a second init() function. In which order do they run?
 5. Print your name right-aligned in a 20-char wide column with Printf.
 6. Exit with a non-zero status: os.Exit(3), then run `echo $?` in your shell.
*/
