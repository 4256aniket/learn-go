// Lesson 10: Pointers
//
// Run:  go run ./10-pointers
//
// KEY IDEAS
//   - A pointer holds the memory ADDRESS of a value. Type *T = "pointer to T".
//   - &x gives the address of x.   *p gives (or sets) the value p points to.
//   - The zero value of a pointer is nil. Dereferencing nil PANICS.
//   - No pointer arithmetic (unlike C). Memory is garbage-collected, so returning
//     a pointer to a local variable is perfectly safe.
//   - Use pointers when: a function must modify the caller's value, the value is
//     large and copying is wasteful, or you need "no value" (nil) as an option.
//   - Slices, maps, channels and functions already contain internal pointers,
//     so you rarely need a pointer TO them.
package main

import "fmt"

type Player struct {
	Name  string
	Score int
}

func incrementValue(n int)    { n++ }  // copy
func incrementPointer(n *int) { *n++ } // original

func resetPlayer(p *Player) {
	p.Score = 0 // same as (*p).Score = 0, Go dereferences automatically
}

// Returning a pointer to a local is fine: Go moves it to the heap ("escape analysis").
func newPlayer(name string) *Player {
	p := Player{Name: name, Score: 10}
	return &p
}

// Optional values: nil means "not provided"
func describe(age *int) string {
	if age == nil {
		return "age unknown"
	}
	return fmt.Sprintf("age %d", *age)
}

// Linked list: the classic pointer-based structure
type Node struct {
	Value int
	Next  *Node
}

func main() {
	x := 42
	p := &x // p is *int

	fmt.Println("x =", x)
	fmt.Println("p =", p, "(an address)")
	fmt.Println("*p =", *p)

	*p = 100 // change x through p
	fmt.Println("after *p = 100, x =", x)

	// Two pointers to the same variable
	q := p
	*q = 7
	fmt.Println("x via q:", x, "| p == q:", p == q)

	// Passing pointers to functions
	n := 1
	incrementValue(n)
	fmt.Println("after incrementValue:", n)
	incrementPointer(&n)
	fmt.Println("after incrementPointer:", n)

	// Pointers to structs
	pl := Player{Name: "Ana", Score: 50}
	resetPlayer(&pl)
	fmt.Printf("after reset: %+v\n", pl)

	pp := newPlayer("Ben")
	pp.Score += 5
	fmt.Printf("newPlayer: %+v\n", *pp)

	// new(T) allocates a zeroed T and returns *T
	counter := new(int)
	*counter += 3
	fmt.Println("new(int):", *counter)

	// nil pointers
	var nothing *Player
	fmt.Println("nil pointer:", nothing, nothing == nil)
	// fmt.Println(nothing.Name) // uncomment: panic: invalid memory address or nil pointer dereference

	age := 30
	fmt.Println(describe(&age), "|", describe(nil))

	// Pointer to a slice element: careful, append may move the array
	s := []int{1, 2, 3}
	first := &s[0]
	*first = 99
	fmt.Println("slice after *first=99:", s)

	// Build and walk a linked list: 1 -> 2 -> 3
	var head *Node
	for i := 3; i >= 1; i-- {
		head = &Node{Value: i, Next: head}
	}
	for cur := head; cur != nil; cur = cur.Next {
		fmt.Print(cur.Value, " -> ")
	}
	fmt.Println("nil")

	// Swap using pointers
	a, b := "left", "right"
	swap(&a, &b)
	fmt.Println("swapped:", a, b)
}

func swap(a, b *string) { *a, *b = *b, *a }

/*
TRY THIS
 1. Uncomment the nil dereference and read the panic.
 2. Write `func reverseList(head *Node) *Node` and print the reversed list.
 3. Write `func appendNode(head *Node, v int) *Node` that adds to the end.
 4. Make a []*Player, change a player through the slice, and check the original changed.
 5. Take &s[0], then append many items to s, then change *first. Does s[0] change? Why not?
 6. Print the addresses of two different variables with %p.
*/
