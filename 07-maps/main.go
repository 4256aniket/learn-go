// Lesson 07: Maps
//
// Run:  go run ./07-maps
//
// KEY IDEAS
//   - map[KeyType]ValueType is a hash table. Keys must be comparable (==):
//     strings, numbers, bools, pointers, arrays, structs of comparable fields. NOT slices or maps.
//   - Reading a missing key returns the ZERO VALUE, not an error.
//   - Use the "comma ok" idiom to tell "missing" from "present with zero value".
//   - Iteration order is RANDOM on purpose. Sort the keys if you need order.
//   - A nil map can be read but writing to it PANICS. Create maps with make or a literal.
//   - Maps are reference-like: passing one to a function lets it modify the same map.
//   - Maps are NOT safe for concurrent writes (see lesson 17).
package main

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

func main() {
	// Creating
	ages := map[string]int{
		"alice": 31,
		"bob":   25, // trailing comma required on multi-line literals
	}
	scores := make(map[string]int) // empty, ready to use

	// Set and get
	ages["carol"] = 40
	scores["alice"] += 10 // missing key reads 0, so += just works
	scores["alice"] += 5
	fmt.Println("ages:", ages, "len:", len(ages))
	fmt.Println("alice's score:", scores["alice"])

	// Missing key -> zero value
	fmt.Println("dave's age:", ages["dave"]) // 0 — but is dave 0 or missing?

	// comma ok
	if age, ok := ages["dave"]; ok {
		fmt.Println("dave is", age)
	} else {
		fmt.Println("dave not found")
	}

	// Delete (no error if the key doesn't exist)
	delete(ages, "bob")
	delete(ages, "nobody")
	fmt.Println("after delete:", ages)

	// Iterating: order changes between runs!
	for name, age := range ages {
		fmt.Println(" ", name, age)
	}

	// Sorted iteration
	ages["zed"], ages["aaron"] = 22, 50
	keys := slices.Sorted(maps.Keys(ages)) // Go 1.23+
	for _, k := range keys {
		fmt.Printf("  %-6s %d\n", k, ages[k])
	}

	// Word frequency: the classic map exercise
	text := "the quick brown fox jumps over the lazy dog the end"
	freq := map[string]int{}
	for _, w := range strings.Fields(text) {
		freq[w]++
	}
	fmt.Println("'the' appears", freq["the"], "times")

	// Map of slices: grouping
	byLen := map[int][]string{}
	for w := range freq {
		byLen[len(w)] = append(byLen[len(w)], w) // nil slice + append works
	}
	for _, l := range slices.Sorted(maps.Keys(byLen)) {
		words := byLen[l]
		slices.Sort(words)
		fmt.Println("  len", l, "->", words)
	}

	// Set: map[T]struct{} (empty struct takes 0 bytes) or map[T]bool
	seen := map[string]struct{}{}
	for _, w := range []string{"go", "rust", "go", "zig", "rust"} {
		seen[w] = struct{}{}
	}
	_, hasGo := seen["go"]
	fmt.Println("unique langs:", len(seen), "has go?", hasGo)

	// Struct keys (comparable) — e.g. grid coordinates
	type point struct{ x, y int }
	board := map[point]string{{0, 0}: "rook", {3, 4}: "queen"}
	fmt.Println("at (3,4):", board[point{3, 4}])

	// Nested maps need inner maps created before writing
	nested := map[string]map[string]int{}
	if nested["fruits"] == nil {
		nested["fruits"] = map[string]int{}
	}
	nested["fruits"]["apple"] = 3
	fmt.Println("nested:", nested)

	// Maps are shared, not copied, when passed around
	addBonus(scores)
	fmt.Println("after addBonus:", scores)

	// A real copy:
	backup := maps.Clone(scores)
	backup["alice"] = 0
	fmt.Println("original still:", scores["alice"])

	// nil map: reads OK, writes panic
	var nilMap map[string]int
	fmt.Println("read from nil map:", nilMap["x"])
	// nilMap["x"] = 1 // uncomment me: panic: assignment to entry in nil map
}

func addBonus(m map[string]int) {
	for k := range m {
		m[k] += 100
	}
}

/*
TRY THIS
 1. Run the program several times. Does the unsorted loop order change?
 2. Uncomment the nil-map write and read the panic.
 3. Try `map[[]int]string{}`. Why won't it compile?
 4. Count how often each LETTER appears in a sentence (map[rune]int).
 5. Invert a map: turn map[string]int into map[int][]string.
 6. Write `intersect(a, b []string) []string` using a set.
*/
