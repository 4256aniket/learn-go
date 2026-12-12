// Lesson 20: Testing
//
// This lesson is run with `go test`, not `go run`:
//
//	go test ./20-testing              run the tests
//	go test -v ./20-testing           verbose: show every test and subtest
//	go test -run Reverse ./20-testing only tests whose name matches "Reverse"
//	go test -cover ./20-testing       show how much code the tests cover
//	go test -bench . ./20-testing     run the benchmarks too
//	go test -fuzz FuzzReverse ./20-testing   fuzzing: Go generates random inputs
//
// KEY IDEAS
//   - Tests live next to the code in files ending in _test.go.
//   - A test is   func TestXxx(t *testing.T)   in the same package.
//   - t.Errorf reports a failure and continues; t.Fatalf reports and stops this test.
//   - TABLE-DRIVEN TESTS are the Go idiom: a slice of cases, one loop, t.Run per case.
//   - Benchmarks:  func BenchmarkXxx(b *testing.B)
//   - Examples:    func ExampleXxx() with an // Output: comment are tests AND docs.
//   - No assertion library needed; plain if + t.Errorf is idiomatic.
//
// This file is the code under test. Read calc_test.go next.
package calc

import (
	"errors"
	"strings"
)

var ErrDivByZero = errors.New("division by zero")

func Add(a, b int) int { return a + b }

func Divide(a, b int) (int, error) {
	if b == 0 {
		return 0, ErrDivByZero
	}
	return a / b, nil
}

// Reverse reverses a string rune by rune.
func Reverse(s string) string {
	r := []rune(s)
	for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
		r[i], r[j] = r[j], r[i]
	}
	return string(r)
}

// IsPalindrome ignores case and spaces.
func IsPalindrome(s string) bool {
	clean := strings.ToLower(strings.ReplaceAll(s, " ", ""))
	return clean == Reverse(clean)
}

// FizzBuzz returns "Fizz", "Buzz", "FizzBuzz" or the number as text.
// There's a deliberate bug for you to find with the tests (see TRY THIS in calc_test.go).
func FizzBuzz(n int) string {
	switch {
	case n%3 == 0:
		return "Fizz"
	case n%5 == 0:
		return "Buzz"
	case n%15 == 0:
		return "FizzBuzz"
	default:
		return itoa(n)
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var b []byte
	for n > 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	if neg {
		b = append([]byte{'-'}, b...)
	}
	return string(b)
}
