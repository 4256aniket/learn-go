// Lesson 06: Arrays and slices
//
// Run:  go run ./06-arrays-slices
//
// KEY IDEAS
//   - ARRAY: fixed length that is part of the type. [3]int and [4]int are different types.
//     Arrays are values: assigning or passing one COPIES all elements.
//   - SLICE: a small descriptor (pointer, length, capacity) that VIEWS an underlying array.
//     []int has no length in its type. Slices are what you use 99% of the time.
//   - len(s) = elements visible; cap(s) = room in the underlying array from s's start.
//   - append may return a NEW underlying array when capacity runs out, so ALWAYS
//     write `s = append(s, ...)`.
//   - Two slices can share the same array: writing through one is visible in the other.
//   - The zero value of a slice is nil; len(nil) == 0 and you can append to it.
package main

import (
	"fmt"
	"slices"
)

func main() {
	// ---------- Arrays ----------
	var a [3]int // [0 0 0]
	a[0] = 10
	b := [3]int{1, 2, 3}
	c := [...]string{"x", "y", "z", "w"} // compiler counts: [4]string
	fmt.Println("arrays:", a, b, c, "len(c) =", len(c))

	copyOfB := b // full copy
	copyOfB[0] = 999
	fmt.Println("b unchanged after copying:", b, copyOfB)

	// ---------- Slices ----------
	s := []int{1, 2, 3} // slice literal (no size in brackets)
	fmt.Println("slice:", s, "len:", len(s), "cap:", cap(s))

	var empty []int // nil slice
	fmt.Println("nil slice:", empty, empty == nil, len(empty))
	empty = append(empty, 42) // appending to nil is fine
	fmt.Println("after append:", empty)

	// make([]T, len, cap) pre-allocates
	m := make([]int, 3, 10)
	fmt.Println("make:", m, len(m), cap(m))

	// Watch capacity grow as we append
	var grow []int
	prevCap := -1
	for i := 0; i < 20; i++ {
		grow = append(grow, i)
		if cap(grow) != prevCap {
			fmt.Printf("len=%2d cap=%2d (new array allocated)\n", len(grow), cap(grow))
			prevCap = cap(grow)
		}
	}

	// ---------- Slicing: s[low:high] (high excluded) ----------
	nums := []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}
	fmt.Println("nums[2:5] =", nums[2:5])
	fmt.Println("nums[:3]  =", nums[:3])
	fmt.Println("nums[7:]  =", nums[7:])

	// !!! Sub-slices SHARE memory with the original
	part := nums[2:5]
	part[0] = 200
	fmt.Println("after part[0]=200, nums =", nums)

	// ...and append on a sub-slice can overwrite the original's elements!
	part = append(part, 500) // part has spare cap, so it writes into nums[5]
	fmt.Println("after append on part, nums =", nums, "<- nums[5] changed!")

	// Use a full slice expression s[low:high:max] to limit cap and force a copy on append
	safe := nums[2:5:5]
	safe = append(safe, 777) // cap was 3, so this allocates a new array
	fmt.Println("safe:", safe, "nums untouched:", nums)

	// Or make an independent copy
	clone := make([]int, len(nums))
	n := copy(clone, nums) // returns number of elements copied
	clone[0] = -1
	fmt.Println("copied", n, "elements; clone:", clone[:3], "orig:", nums[:3])

	// ---------- Common operations ----------
	list := []string{"a", "b", "c", "d", "e"}

	// remove index 2
	i := 2
	list = append(list[:i], list[i+1:]...)
	fmt.Println("removed idx 2:", list)

	// insert "X" at index 1
	list = slices.Insert(list, 1, "X")
	fmt.Println("inserted:", list)

	// the slices package (Go 1.21+) has many helpers
	fmt.Println("contains c?", slices.Contains(list, "c"), "index of d:", slices.Index(list, "d"))
	scores := []int{5, 2, 9, 1}
	slices.Sort(scores)
	fmt.Println("sorted:", scores, "max:", slices.Max(scores))
	slices.Reverse(scores)
	fmt.Println("reversed:", scores)

	// ---------- 2D slices ----------
	grid := make([][]rune, 3)
	for r := range grid {
		grid[r] = make([]rune, 3)
		for col := range grid[r] {
			grid[r][col] = '.'
		}
	}
	grid[1][1] = 'X'
	for _, row := range grid {
		fmt.Println(string(row))
	}

	// Slices are passed as the small descriptor: the function can modify elements...
	data := []int{1, 2, 3}
	double(data)
	fmt.Println("after double:", data)
	// ...but an append inside a function is not seen by the caller unless returned
	appendInside(data)
	fmt.Println("after appendInside:", data, "(no 4!)")
	data = appendAndReturn(data)
	fmt.Println("after appendAndReturn:", data)
}

func double(s []int) {
	for i := range s {
		s[i] *= 2
	}
}

func appendInside(s []int) { s = append(s, 4); _ = s }

func appendAndReturn(s []int) []int { return append(s, 4) }

/*
TRY THIS
 1. Access nums[20]. Read the runtime panic message.
 2. Write a function that passes an ARRAY [3]int and modifies it. Is the caller's array changed?
 3. Write `reverse(s []int)` in place with two indices swapping toward the middle.
 4. Change `make([]int, 3, 10)` to `make([]int, 0, 10)` and append 3 items. Compare.
 5. Write `chunk(s []int, size int) [][]int` that splits [1..10] into chunks of 3.
 6. Remove duplicates from []int{1,1,2,3,3,3,4} (hint: slices.Sort then slices.Compact).
*/
