// Lesson 11: Interfaces
//
// Run:  go run ./11-interfaces
//
// KEY IDEAS
//   - An interface is a SET OF METHOD SIGNATURES. Any type that has those methods
//     satisfies the interface AUTOMATICALLY. There is no `implements` keyword.
//   - This lets you write code against behaviour ("anything with Area()") instead
//     of concrete types. It's Go's main tool for polymorphism.
//   - Keep interfaces small. Many std ones have 1 method: io.Reader, io.Writer, fmt.Stringer, error.
//   - `any` (= interface{}) has no methods, so every type satisfies it.
//   - Type assertion  v, ok := i.(T)  gets the concrete value back.
//     Type switch     switch v := i.(type) { ... }  branches on the concrete type.
//   - Method sets: if methods have POINTER receivers, only *T satisfies the interface, not T.
//   - Idiom: "accept interfaces, return concrete types".
package main

import (
	"fmt"
	"io"
	"math"
	"os"
	"strings"
)

// ---------- Defining and satisfying ----------
type Shape interface {
	Area() float64
	Perimeter() float64
}

type Rect struct{ W, H float64 }
type Circle struct{ R float64 }

func (r Rect) Area() float64        { return r.W * r.H }
func (r Rect) Perimeter() float64   { return 2 * (r.W + r.H) }
func (c Circle) Area() float64      { return math.Pi * c.R * c.R }
func (c Circle) Perimeter() float64 { return 2 * math.Pi * c.R }

// fmt.Stringer: implement String() and fmt uses it for printing
func (c Circle) String() string { return fmt.Sprintf("Circle(r=%.1f)", c.R) }

// Works with ANY Shape, now and in the future
func printShape(s Shape) {
	fmt.Printf("%-16v area=%7.2f  perimeter=%6.2f\n", s, s.Area(), s.Perimeter())
}

func totalArea(shapes ...Shape) float64 {
	sum := 0.0
	for _, s := range shapes {
		sum += s.Area()
	}
	return sum
}

// Compile-time check that a type satisfies an interface (a common idiom):
var _ Shape = Rect{}
var _ Shape = Circle{}

// ---------- Interface composition ----------
type Speaker interface{ Speak() string }
type Mover interface{ Move() string }
type Animal interface {
	Speaker
	Mover
}

type Dog struct{ Name string }

func (d Dog) Speak() string { return d.Name + " says woof" }
func (d Dog) Move() string  { return d.Name + " runs" }

type Robot struct{ battery int }

// Pointer receivers: only *Robot satisfies Speaker
func (r *Robot) Speak() string {
	r.battery--
	return fmt.Sprintf("beep (battery %d)", r.battery)
}

// ---------- Interfaces from the standard library ----------
// io.Writer has one method: Write([]byte) (int, error).
// Our type satisfies it, so it works with fmt.Fprintf, io.Copy, etc.
type UpperWriter struct{ w io.Writer }

func (u UpperWriter) Write(p []byte) (int, error) {
	return u.w.Write([]byte(strings.ToUpper(string(p))))
}

// ---------- Type switch ----------
func describe(i any) string {
	switch v := i.(type) {
	case nil:
		return "nil"
	case int:
		return fmt.Sprintf("int %d (doubled: %d)", v, v*2)
	case string:
		return fmt.Sprintf("string %q of length %d", v, len(v))
	case Shape:
		return fmt.Sprintf("a Shape with area %.2f", v.Area())
	case error:
		return "an error: " + v.Error()
	default:
		return fmt.Sprintf("something else: %T", v)
	}
}

func main() {
	shapes := []Shape{Rect{3, 4}, Circle{1}, Rect{W: 10, H: 2}}
	for _, s := range shapes {
		printShape(s)
	}
	fmt.Printf("total area: %.2f\n", totalArea(shapes...))

	// An interface value holds (concrete type, value)
	var s Shape = Circle{2}
	fmt.Printf("dynamic type: %T, value: %v\n", s, s)

	// Type assertion
	if c, ok := s.(Circle); ok {
		fmt.Println("it's a circle with radius", c.R)
	}
	if _, ok := s.(Rect); !ok {
		fmt.Println("it's not a Rect")
	}
	// Without ", ok" a failed assertion PANICS:
	// r := s.(Rect)  // uncomment to see

	// Composition
	var a Animal = Dog{"Rex"}
	fmt.Println(a.Speak(), "|", a.Move())
	var sp Speaker = a // an Animal is also a Speaker
	fmt.Println(sp.Speak())

	// Method sets
	robot := &Robot{battery: 3}
	speakers := []Speaker{Dog{"Fido"}, robot}
	// speakers = append(speakers, Robot{}) // won't compile: Robot (not *Robot) lacks Speak
	for _, sp := range speakers {
		fmt.Println(sp.Speak())
	}

	// Plugging our type into the standard library
	uw := UpperWriter{os.Stdout}
	fmt.Fprintf(uw, "this goes through UpperWriter, %d%%\n", 100)
	io.Copy(uw, strings.NewReader("io.Copy works too because we are an io.Writer\n"))

	// any + type switch
	for _, v := range []any{42, "hello", Rect{1, 2}, fmt.Errorf("oops"), 3.14, nil} {
		fmt.Println(describe(v))
	}

	// GOTCHA: an interface holding a nil pointer is NOT nil
	var rp *Robot = nil
	var iface Speaker = rp
	fmt.Println("rp == nil:", rp == nil, "| iface == nil:", iface == nil, "(type is set, value is nil)")
}

/*
TRY THIS
 1. Add a Triangle type (sides a, b, c; use Heron's formula for area) and add it to shapes.
    You don't change printShape at all — that's the point.
 2. Remove Perimeter() from Circle. Read the error at `var _ Shape = Circle{}`.
 3. Write a `Notifier` interface with Notify(msg string) error, and Email and SMS types.
    Write `broadcast(ns []Notifier, msg string)`.
 4. Give Rect a String() method and watch printShape's output change.
 5. Uncomment `r := s.(Rect)` and read the panic.
 6. Write a type that implements io.Reader returning the letters a..z, and read it with io.ReadAll.
*/
