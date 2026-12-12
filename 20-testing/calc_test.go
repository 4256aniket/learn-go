package calc

import (
	"errors"
	"fmt"
	"testing"
	"unicode/utf8"
)

// ---------- The simplest test ----------
func TestAdd(t *testing.T) {
	got := Add(2, 3)
	want := 5
	if got != want {
		t.Errorf("Add(2, 3) = %d, want %d", got, want)
	}
}

// ---------- Table-driven test with subtests ----------
func TestReverse(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"empty", "", ""},
		{"single", "a", "a"},
		{"ascii", "hello", "olleh"},
		{"unicode", "héllo 世界", "界世 olléh"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := Reverse(tc.in); got != tc.want {
				t.Errorf("Reverse(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestIsPalindrome(t *testing.T) {
	tests := map[string]bool{ // a map works as a table too (runs in random order)
		"racecar":           true,
		"Never odd or even": true,
		"gopher":            false,
		"":                  true,
	}
	for in, want := range tests {
		if got := IsPalindrome(in); got != want {
			t.Errorf("IsPalindrome(%q) = %v, want %v", in, got, want)
		}
	}
}

// ---------- Testing errors ----------
func TestDivide(t *testing.T) {
	got, err := Divide(10, 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err) // Fatal: no point continuing
	}
	if got != 5 {
		t.Errorf("Divide(10, 2) = %d, want 5", got)
	}

	_, err = Divide(1, 0)
	if !errors.Is(err, ErrDivByZero) {
		t.Errorf("Divide(1, 0) error = %v, want ErrDivByZero", err)
	}
}

// ---------- This test FAILS on purpose: FizzBuzz has a bug. Find and fix it! ----------
func TestFizzBuzz(t *testing.T) {
	tests := []struct {
		in   int
		want string
	}{
		{1, "1"},
		{3, "Fizz"},
		{5, "Buzz"},
		{15, "FizzBuzz"},
		{30, "FizzBuzz"},
		{98, "98"},
	}
	for _, tc := range tests {
		t.Run(fmt.Sprint(tc.in), func(t *testing.T) {
			if got := FizzBuzz(tc.in); got != tc.want {
				t.Errorf("FizzBuzz(%d) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

// ---------- Benchmark: go test -bench . ./20-testing ----------
func BenchmarkReverse(b *testing.B) {
	for b.Loop() { // Go 1.24+. On older Go: for i := 0; i < b.N; i++ {
		Reverse("the quick brown fox jumps over the lazy dog")
	}
}

// ---------- Example: checked by go test, shown by go doc ----------
func ExampleReverse() {
	fmt.Println(Reverse("gopher"))
	// Output: rehpog
}

// ---------- Fuzz test: go test -fuzz FuzzReverse ./20-testing ----------
// Normal `go test` only runs the seed inputs. With -fuzz, Go keeps inventing new ones.
func FuzzReverse(f *testing.F) {
	for _, seed := range []string{"hello", "", "世界", "!12345"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, s string) {
		if !utf8.ValidString(s) {
			t.Skip("invalid UTF-8 can't round-trip through []rune")
		}
		if got := Reverse(Reverse(s)); got != s {
			t.Errorf("Reverse(Reverse(%q)) = %q", s, got)
		}
	})
}

/*
TRY THIS
 1. Run `go test -v ./20-testing`. TestFizzBuzz fails. Read the failure messages,
    find the bug in calc.go and fix it until everything passes.
 2. Add a test case to TestReverse that you think will fail, and watch it fail.
 3. Run `go test -cover ./20-testing`. Which lines aren't tested? Try
    `go test -coverprofile=c.out ./20-testing && go tool cover -html=c.out`.
 4. Remove the t.Skip line in FuzzReverse and run `go test -fuzz FuzzReverse ./20-testing`.
    The fuzzer finds an input that breaks Reverse. Look in testdata/fuzz for it.
 5. Write tests for itoa, including negative numbers and 0.
 6. Go back to an earlier lesson, move a function into its own package, and test it.
*/
