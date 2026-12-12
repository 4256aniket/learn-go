// Lesson 08: Strings, bytes and runes
//
// Run:  go run ./08-strings-runes
//
// KEY IDEAS
//   - A string is an IMMUTABLE sequence of BYTES, usually UTF-8 text.
//   - len(s) counts BYTES, not characters. "é" is 2 bytes, "世" is 3.
//   - s[i] gives a byte. `for i, r := range s` decodes UTF-8 and gives RUNES
//     (Unicode code points) along with their byte offset.
//   - To change characters, convert to []rune or []byte, change, convert back.
//   - Building strings in a loop with + creates many copies; use strings.Builder.
//   - Raw strings use backticks: no escapes, can span lines.
package main

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

func main() {
	s := "héllo, 世界"
	fmt.Println("string:", s)
	fmt.Println("len (bytes):", len(s))
	fmt.Println("rune count: ", utf8.RuneCountInString(s))

	// Indexing gives bytes
	fmt.Printf("s[0]=%v (%c)  s[1]=%v (half of é!)\n", s[0], s[0], s[1])

	// range gives runes and their BYTE offsets — note the jumps
	for i, r := range s {
		fmt.Printf("%d:%c ", i, r)
	}
	fmt.Println()

	// []rune for character-level work
	runes := []rune(s)
	fmt.Println("runes[7] =", string(runes[7]), "| runes:", len(runes))

	// Strings are immutable: s[0] = 'H' won't compile. Convert instead:
	b := []byte("hello")
	b[0] = 'H'
	fmt.Println("modified via []byte:", string(b))

	fmt.Println("reverse:", reverse("hello, 世界"))

	// Raw string literal
	raw := `C:\no\escapes\here
second line, "quotes" are fine`
	fmt.Println(raw)

	// ---------- the strings package ----------
	t := "  Go is fun, Go is fast  "
	fmt.Printf("TrimSpace:  %q\n", strings.TrimSpace(t))
	fmt.Println("Contains:  ", strings.Contains(t, "fun"))
	fmt.Println("Count Go:  ", strings.Count(t, "Go"))
	fmt.Println("Index fun: ", strings.Index(t, "fun"))
	fmt.Println("Replace:   ", strings.ReplaceAll(t, "Go", "Gopher"))
	fmt.Println("Upper:     ", strings.ToUpper(t))
	fmt.Println("HasPrefix: ", strings.HasPrefix("golang", "go"))
	fmt.Printf("Split:      %q\n", strings.Split("a,b,,c", ","))
	fmt.Printf("Fields:     %q\n", strings.Fields(t)) // splits on any whitespace
	fmt.Println("Join:      ", strings.Join([]string{"x", "y", "z"}, "-"))
	fmt.Println("Repeat:    ", strings.Repeat("=", 20))
	fmt.Println("EqualFold: ", strings.EqualFold("Go", "GO")) // case-insensitive equal

	before, after, found := strings.Cut("key=value", "=")
	fmt.Println("Cut:       ", before, after, found)

	// ---------- strings.Builder for efficient building ----------
	var sb strings.Builder
	for i := 0; i < 5; i++ {
		fmt.Fprintf(&sb, "[%d]", i) // Builder is an io.Writer
	}
	sb.WriteString(" done")
	fmt.Println("builder:", sb.String())

	// ---------- unicode package ----------
	mixed := "Go 1.22 Rocks!"
	var letters, digits, spaces, upper int
	for _, r := range mixed {
		switch {
		case unicode.IsLetter(r):
			letters++
			if unicode.IsUpper(r) {
				upper++
			}
		case unicode.IsDigit(r):
			digits++
		case unicode.IsSpace(r):
			spaces++
		}
	}
	fmt.Printf("letters=%d (upper=%d) digits=%d spaces=%d\n", letters, upper, digits, spaces)

	fmt.Println("palindrome 'A man, a plan, a canal: Panama'?", isPalindrome("A man, a plan, a canal: Panama"))

	// Comparing strings: ==, <, > compare byte-by-byte
	fmt.Println(`"apple" < "banana":`, "apple" < "banana", `| "Z" < "a":`, "Z" < "a")
}

func reverse(s string) string {
	r := []rune(s) // reversing bytes would break multi-byte characters
	for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
		r[i], r[j] = r[j], r[i] // swap without a temp variable
	}
	return string(r)
}

func isPalindrome(s string) bool {
	var clean []rune
	for _, r := range strings.ToLower(s) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			clean = append(clean, r)
		}
	}
	for i, j := 0, len(clean)-1; i < j; i, j = i+1, j-1 {
		if clean[i] != clean[j] {
			return false
		}
	}
	return true
}

/*
TRY THIS
 1. Reverse "世界" by bytes instead of runes (use []byte). What gets printed?
 2. Write `capitalize(s string) string` that uppercases the first letter of each word.
 3. Write `countVowels(s string) int`.
 4. Build a 1000-number comma-separated string with + and then with strings.Builder.
 5. Write a Caesar cipher that shifts letters by n and leaves other characters alone.
 6. Parse "name=Ann;age=30;city=Pune" into a map[string]string using Split and Cut.
*/
