// Lesson 13: defer, panic and recover
//
// Run:  go run ./13-defer-panic-recover
//
// KEY IDEAS
//   - `defer f()` schedules f to run when the surrounding FUNCTION returns
//     (normally or by panic). Typical use: cleanup right next to the setup,
//         f, err := os.Open(p); if err != nil {...}; defer f.Close()
//   - Multiple defers run in LIFO order (last deferred runs first).
//   - Arguments to a deferred call are evaluated IMMEDIATELY, when defer runs,
//     not when the deferred function finally executes.
//   - A deferred closure can read and change NAMED return values.
//   - panic stops normal execution and unwinds the stack, running defers.
//     If nothing recovers, the program crashes with a stack trace.
//   - recover() inside a deferred function stops a panic and returns its value.
//     Use it at boundaries (e.g. an HTTP handler) so one bad request doesn't kill the server.
package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

func deferOrder() {
	fmt.Println("start")
	for i := 1; i <= 3; i++ {
		defer fmt.Println("deferred", i) // runs 3, 2, 1
	}
	fmt.Println("end of function body")
}

func argsEvaluatedEarly() {
	x := 1
	defer fmt.Println("defer saw x =", x) // x captured NOW as 1
	defer func() { fmt.Println("closure sees x =", x) }() // reads x at run time: 2
	x = 2
}

// Timing a function with defer
func slowWork() {
	defer timer("slowWork")()
	time.Sleep(50 * time.Millisecond)
}

func timer(name string) func() {
	start := time.Now()
	return func() { fmt.Printf("%s took %v\n", name, time.Since(start).Round(time.Millisecond)) }
}

// Defer modifying a named result
func tripled() (result int) {
	defer func() { result *= 3 }()
	return 5 // sets result = 5, then the defer makes it 15
}

// Real-world defer: closing a file
func writeTemp() error {
	path := filepath.Join(os.TempDir(), "learn-go-demo.txt")
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer os.Remove(path) // runs second
	defer f.Close()       // runs first

	_, err = f.WriteString("hello from defer lesson\n")
	fmt.Println("wrote", path)
	return err
}

// ---------- panic and recover ----------
func mayPanic(n int) int {
	nums := []int{1, 2, 3}
	return nums[n] // index out of range panics if n >= 3
}

// safeCall turns a panic into an error
func safeCall(n int) (val int, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("recovered: %v", r)
		}
	}()
	return mayPanic(n), nil
}

func mustPositive(n int) int {
	if n < 0 {
		panic(fmt.Sprintf("mustPositive got %d", n)) // a deliberate panic for "this is a bug"
	}
	return n
}

func main() {
	deferOrder()
	fmt.Println()
	argsEvaluatedEarly()
	fmt.Println()
	slowWork()
	fmt.Println("tripled():", tripled())
	if err := writeTemp(); err != nil {
		fmt.Println("writeTemp error:", err)
	}

	fmt.Println()
	for _, n := range []int{1, 5} {
		v, err := safeCall(n)
		fmt.Printf("safeCall(%d) -> val=%d err=%v\n", n, v, err)
	}

	_, err := safeCallFn(func() { mustPositive(-1) })
	fmt.Println("mustPositive(-1) ->", err)

	_, err = safeCallFn(func() {
		var m map[string]int
		m["boom"] = 1
	})
	fmt.Println("nil map write ->", err)

	_, err = safeCallFn(func() { panic(errors.New("custom error value")) })
	fmt.Println("panic(error) ->", err)

	fmt.Println("\nprogram still running. Now an UNRECOVERED panic (defer still runs):")
	defer fmt.Println("main's defer runs even during a panic")
	mustPositive(-42)
	fmt.Println("never printed")
}

func safeCallFn(f func()) (ok bool, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("%v", r)
		}
	}()
	f()
	return true, nil
}

/*
TRY THIS
 1. Before running, predict the full output order. Then run and compare.
 2. Remove the recover() in safeCall and run again. What happens at safeCall(5)?
 3. Write a function that opens two files and closes both with defer.
    Which closes first?
 4. Call recover() directly in main (not in a deferred function). Does it stop a panic?
 5. Use defer + a named return to add context to any error:
      defer func() { if err != nil { err = fmt.Errorf("load: %w", err) } }()
 6. The exit status of an unrecovered panic is 2. Check with `echo $?`.
*/
