// Lesson 09: Structs, methods and embedding
//
// Run:  go run ./09-structs-methods
//
// KEY IDEAS
//   - A struct groups named fields. Go has no classes; structs + methods fill that role.
//   - A METHOD is a function with a receiver: func (r Rect) Area() float64.
//   - VALUE receiver (r Rect): works on a copy, can't modify the original.
//     POINTER receiver (r *Rect): can modify the original and avoids copying big structs.
//     Rule of thumb: if any method needs a pointer receiver, use pointers for all of them.
//   - Go calls methods conveniently: with `v := Rect{}` you can call v.Scale(2)
//     even though Scale has a pointer receiver (Go does (&v).Scale(2) for you).
//   - EMBEDDING puts one struct inside another; the inner fields and methods are
//     "promoted" to the outer one. It is composition, not inheritance.
//   - Constructors are just functions, by convention named NewXxx.
package main

import (
	"fmt"
	"math"
	"strings"
)

type Rect struct {
	Width, Height float64
}

// Value receiver: reads only
func (r Rect) Area() float64      { return r.Width * r.Height }
func (r Rect) Perimeter() float64 { return 2 * (r.Width + r.Height) }

// Pointer receiver: modifies the struct
func (r *Rect) Scale(f float64) {
	r.Width *= f
	r.Height *= f
}

// This looks like it modifies, but the receiver is a copy!
func (r Rect) BrokenScale(f float64) {
	r.Width *= f
	r.Height *= f
}

type Circle struct{ Radius float64 }

func (c Circle) Area() float64 { return math.Pi * c.Radius * c.Radius }

// ---------- Constructor + unexported fields (encapsulation) ----------
type BankAccount struct {
	Owner   string  // exported: other packages can read/write
	balance float64 // unexported: only this package can touch it
}

func NewBankAccount(owner string, initial float64) *BankAccount {
	return &BankAccount{Owner: owner, balance: initial}
}

func (a *BankAccount) Deposit(amount float64) { a.balance += amount }

func (a *BankAccount) Withdraw(amount float64) error {
	if amount > a.balance {
		return fmt.Errorf("insufficient funds: have %.2f, need %.2f", a.balance, amount)
	}
	a.balance -= amount
	return nil
}

func (a *BankAccount) Balance() float64 { return a.balance }

// ---------- Embedding ----------
type Address struct {
	City, Country string
}

func (a Address) Label() string { return a.City + ", " + a.Country }

type Person struct {
	Name string
	Age  int
}

func (p Person) Greet() string { return "Hi, I'm " + p.Name }

type Employee struct {
	Person  // embedded: Employee gets Name, Age and Greet()
	Address // embedded too
	Company string
}

// Employee can "override" Greet by defining its own; the inner one is still reachable.
func (e Employee) Greet() string {
	return e.Person.Greet() + " and I work at " + e.Company
}

// ---------- Struct tags (metadata read by packages like encoding/json) ----------
type User struct {
	ID    int    `json:"id"`
	Email string `json:"email,omitempty"`
}

func main() {
	// Creating structs
	r1 := Rect{Width: 3, Height: 4} // named fields (preferred)
	r2 := Rect{5, 6}                // positional (fragile if fields change)
	var r3 Rect                     // zero value: {0 0}
	r4 := &Rect{Width: 1, Height: 1} // pointer to a new struct

	fmt.Printf("%+v %+v %+v %+v\n", r1, r2, r3, *r4)
	fmt.Println("r1 area:", r1.Area(), "perimeter:", r1.Perimeter())

	r1.BrokenScale(10)
	fmt.Println("after BrokenScale:", r1, "(unchanged)")
	r1.Scale(10) // Go takes &r1 automatically
	fmt.Println("after Scale:      ", r1)

	r4.Scale(2)
	fmt.Println("r4 via pointer:", r4.Width, r4.Area()) // r4.Width == (*r4).Width

	// Structs are values: assignment copies
	copyR := r2
	copyR.Width = 100
	fmt.Println("r2 still:", r2.Width)

	// Structs with comparable fields can be compared with ==
	fmt.Println("Rect{2, 2} == *r4?", Rect{2, 2} == *r4)

	// Anonymous struct: handy for one-off data, e.g. test tables
	config := struct {
		Host string
		Port int
	}{"localhost", 8080}
	fmt.Printf("config: %+v\n", config)

	// Encapsulation in action
	acct := NewBankAccount("Aniket", 100)
	acct.Deposit(50)
	if err := acct.Withdraw(500); err != nil {
		fmt.Println("error:", err)
	}
	fmt.Printf("%s has %.2f\n", acct.Owner, acct.Balance())

	// Embedding in action
	e := Employee{
		Person:  Person{Name: "Riya", Age: 29},
		Address: Address{City: "Pune", Country: "India"},
		Company: "Gopher Inc",
	}
	fmt.Println(e.Name, e.Age, e.City) // promoted fields
	fmt.Println(e.Label())             // promoted method from Address
	fmt.Println(e.Greet())             // Employee's own Greet
	fmt.Println(e.Person.Greet())      // the embedded one

	// Method values: a method bound to a specific receiver
	area := r2.Area
	fmt.Println("method value:", area())

	// A slice of structs and a method that works over them
	shapes := []Rect{{1, 2}, {3, 4}, {5, 6}}
	total := 0.0
	for _, s := range shapes {
		total += s.Area()
	}
	fmt.Println("total area:", total)

	// Gotcha: range gives a COPY of each element
	for _, s := range shapes {
		s.Scale(100) // scales the copy only
	}
	fmt.Println("after scaling copies:", shapes)
	for i := range shapes {
		shapes[i].Scale(2) // scales the real element
	}
	fmt.Println("after scaling by index:", shapes)

	fmt.Println(strings.Repeat("-", 20))
	fmt.Printf("%+v\n", User{ID: 1, Email: "a@b.c"})
	fmt.Println("circle area:", Circle{Radius: 2}.Area())
}

/*
TRY THIS
 1. Change Scale to a value receiver. What happens to r1 after Scale(10)?
 2. Add a `Stack` struct holding []int with Push, Pop (returning (int, bool)) and Len methods.
 3. Give Person a Birthday() method that increases Age. Does it need a pointer receiver?
 4. Try setting acct.balance from another package (do this after lesson 19).
 5. Add a String() string method to Rect and print it with fmt.Println.
 6. Embed *Address (a pointer) in Employee instead. What changes when it's nil?
 7. Marshal User to JSON with encoding/json (json.Marshal) and see the tags at work.
*/
