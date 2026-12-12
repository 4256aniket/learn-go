// Lesson 12: Errors
//
// Run:  go run ./12-errors
//
// KEY IDEAS
//   - Errors are ordinary VALUES, not exceptions. `error` is a built-in interface:
//         type error interface { Error() string }
//   - Functions that can fail return an error as their LAST result. nil means success.
//   - The caller checks immediately:  if err != nil { return ..., err }
//   - Create errors with errors.New("...") or fmt.Errorf("... %v", x).
//   - WRAP errors to add context with %w:  fmt.Errorf("loading config: %w", err)
//   - errors.Is(err, target)   -> is target anywhere in the wrap chain? (sentinel values)
//   - errors.As(err, &target)  -> is there an error of this TYPE in the chain? (custom types)
//   - panic is for truly unrecoverable bugs, not normal failures (lesson 13).
package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"
)

// ---------- Sentinel errors: package-level values to compare against ----------
var (
	ErrNotFound     = errors.New("not found")
	ErrInsufficient = errors.New("insufficient funds")
)

// ---------- Custom error type: carries extra data ----------
type ValidationError struct {
	Field  string
	Reason string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("invalid %s: %s", e.Field, e.Reason)
}

// ---------- A small "service" ----------
var accounts = map[string]int{"alice": 100, "bob": 20}

func findBalance(user string) (int, error) {
	bal, ok := accounts[user]
	if !ok {
		return 0, fmt.Errorf("user %q: %w", user, ErrNotFound) // wrap a sentinel
	}
	return bal, nil
}

func validateAmount(amount int) error {
	if amount <= 0 {
		return &ValidationError{Field: "amount", Reason: "must be positive"}
	}
	return nil
}

func transfer(from, to string, amount int) error {
	if err := validateAmount(amount); err != nil {
		return fmt.Errorf("transfer: %w", err)
	}
	bal, err := findBalance(from)
	if err != nil {
		return fmt.Errorf("transfer from: %w", err)
	}
	if _, err := findBalance(to); err != nil {
		return fmt.Errorf("transfer to: %w", err)
	}
	if bal < amount {
		return fmt.Errorf("transfer %d from %s (balance %d): %w", amount, from, bal, ErrInsufficient)
	}
	accounts[from] -= amount
	accounts[to] += amount
	return nil
}

// Handling errors from the caller's side
func handle(err error) {
	var vErr *ValidationError
	switch {
	case err == nil:
		fmt.Println("  OK", accounts)
	case errors.Is(err, ErrNotFound):
		fmt.Println("  404-ish ->", err)
	case errors.Is(err, ErrInsufficient):
		fmt.Println("  payment declined ->", err)
	case errors.As(err, &vErr):
		fmt.Printf("  bad input on field %q -> %v\n", vErr.Field, err)
	default:
		fmt.Println("  unexpected ->", err)
	}
}

func main() {
	fmt.Println("alice -> bob 30:")
	handle(transfer("alice", "bob", 30))

	fmt.Println("alice -> zoe 10:")
	handle(transfer("alice", "zoe", 10))

	fmt.Println("bob -> alice 999:")
	handle(transfer("bob", "alice", 999))

	fmt.Println("alice -> bob -5:")
	handle(transfer("alice", "bob", -5))

	// Unwrapping manually to see the chain
	err := transfer("ghost", "bob", 1)
	fmt.Println("\nchain:")
	for e := err; e != nil; e = errors.Unwrap(e) {
		fmt.Printf("  %T: %v\n", e, e)
	}

	// Errors from the standard library work the same way
	_, err = os.Open("/definitely/not/here.txt")
	fmt.Println("\nos.Open error:", err)
	fmt.Println("is os.ErrNotExist?", errors.Is(err, os.ErrNotExist))
	var pathErr *os.PathError
	if errors.As(err, &pathErr) {
		fmt.Println("PathError op:", pathErr.Op, "path:", pathErr.Path)
	}

	_, err = strconv.Atoi("abc")
	var numErr *strconv.NumError
	if errors.As(err, &numErr) {
		fmt.Println("NumError: func", numErr.Func, "input", numErr.Num, "err", numErr.Err)
	}

	// Combine several errors (Go 1.20+)
	joined := errors.Join(validateAmount(0), ErrNotFound)
	fmt.Println("\njoined:\n" + joined.Error())
	fmt.Println("joined contains ErrNotFound?", errors.Is(joined, ErrNotFound))

	// Why %w and not %v? %v flattens to text and breaks errors.Is:
	flat := fmt.Errorf("context: %v", ErrNotFound)
	fmt.Println("\nflattened error still matches ErrNotFound?", errors.Is(flat, ErrNotFound))
}

/*
TRY THIS
 1. Change a %w to %v in transfer() and see which handle() branch stops matching.
 2. Add ErrSameAccount and return it when from == to.
 3. Add a RateLimitError type with a RetryAfter int field and handle it with errors.As.
 4. Write `readConfig(path string) (map[string]string, error)` that reads "k=v" lines
    from a file (os.ReadFile) and wraps every error with the line number.
 5. Ignore an error with `_` somewhere and think about what could go wrong later.
*/
