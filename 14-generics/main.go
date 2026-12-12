// Lesson 14: Generics (type parameters, Go 1.18+)
//
// Run:  go run ./14-generics
//
// KEY IDEAS
//   - Type parameters let one function or type work with many types while
//     keeping full type safety:  func Map[T, U any](s []T, f func(T) U) []U
//   - A CONSTRAINT says what a type parameter must support. It is an interface:
//       any                -> anything (but you can't use + or < on it)
//       comparable         -> supports == and != (needed for map keys)
//       cmp.Ordered        -> supports < > <= >= (ints, floats, strings)
//       custom: interface{ ~int | ~float64 }  (~ means "or any type based on it")
//   - The compiler usually INFERS type arguments: Map(nums, f), not Map[int, string](nums, f).
//   - Reach for generics for containers and algorithms. Use interfaces when what
//     varies is BEHAVIOUR (methods).
package main

import (
	"cmp"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// ---------- Generic functions ----------
func Map[T, U any](s []T, f func(T) U) []U {
	out := make([]U, 0, len(s))
	for _, v := range s {
		out = append(out, f(v))
	}
	return out
}

func Filter[T any](s []T, keep func(T) bool) []T {
	var out []T
	for _, v := range s {
		if keep(v) {
			out = append(out, v)
		}
	}
	return out
}

func Reduce[T, A any](s []T, init A, f func(A, T) A) A {
	acc := init
	for _, v := range s {
		acc = f(acc, v)
	}
	return acc
}

func MaxOf[T cmp.Ordered](s []T) (T, error) {
	var zero T // the zero value of whatever T is
	if len(s) == 0 {
		return zero, errors.New("empty slice")
	}
	m := s[0]
	for _, v := range s[1:] {
		if v > m {
			m = v
		}
	}
	return m, nil
}

func Contains[T comparable](s []T, target T) bool {
	for _, v := range s {
		if v == target {
			return true
		}
	}
	return false
}

// ---------- Custom constraint ----------
type Number interface {
	~int | ~int64 | ~float64 // ~int also allows `type Celsius int`
}

func Sum[T Number](nums []T) T {
	var total T
	for _, n := range nums {
		total += n
	}
	return total
}

type Rupees int // based on int, so it satisfies ~int

// ---------- Generic types ----------
type Stack[T any] struct {
	items []T
}

func (s *Stack[T]) Push(v T) { s.items = append(s.items, v) }

func (s *Stack[T]) Pop() (T, bool) {
	var zero T
	if len(s.items) == 0 {
		return zero, false
	}
	last := s.items[len(s.items)-1]
	s.items = s.items[:len(s.items)-1]
	return last, true
}

func (s *Stack[T]) Len() int { return len(s.items) }

// A generic key/value pair and a function using two type params
type Pair[K comparable, V any] struct {
	Key K
	Val V
}

func (p Pair[K, V]) String() string { return fmt.Sprintf("%v=%v", p.Key, p.Val) }

func GroupBy[T any, K comparable](s []T, key func(T) K) map[K][]T {
	out := make(map[K][]T)
	for _, v := range s {
		k := key(v)
		out[k] = append(out[k], v)
	}
	return out
}

// A generic Set built on a map
type Set[T comparable] map[T]struct{}

func NewSet[T comparable](items ...T) Set[T] {
	s := Set[T]{}
	for _, it := range items {
		s[it] = struct{}{}
	}
	return s
}

func (s Set[T]) Has(v T) bool { _, ok := s[v]; return ok }

func main() {
	nums := []int{1, 2, 3, 4, 5, 6}

	squares := Map(nums, func(n int) int { return n * n })
	labels := Map(nums, func(n int) string { return "#" + strconv.Itoa(n) }) // T=int, U=string
	evens := Filter(nums, func(n int) bool { return n%2 == 0 })
	total := Reduce(nums, 0, func(acc, n int) int { return acc + n })
	joined := Reduce(nums, "", func(acc string, n int) string { return acc + strconv.Itoa(n) })

	fmt.Println("squares:", squares)
	fmt.Println("labels: ", labels)
	fmt.Println("evens:  ", evens)
	fmt.Println("total:  ", total, "| joined:", joined)

	mi, _ := MaxOf([]int{3, 9, 2})
	mf, _ := MaxOf([]float64{1.5, -2, 0.7})
	ms, _ := MaxOf([]string{"pear", "apple", "zucchini"})
	_, err := MaxOf([]int{})
	fmt.Println("max:", mi, mf, ms, "| empty:", err)

	fmt.Println("contains go?", Contains([]string{"rust", "go"}, "go"))

	fmt.Println("Sum ints:", Sum([]int{1, 2, 3}), "Sum floats:", Sum([]float64{0.5, 0.25}))
	fmt.Println("Sum rupees:", Sum([]Rupees{100, 250}))

	// Generic type: specify T when creating
	var s Stack[string]
	s.Push("a")
	s.Push("b")
	s.Push("c")
	for s.Len() > 0 {
		v, _ := s.Pop()
		fmt.Print(v, " ")
	}
	fmt.Println("<- popped in LIFO order")

	intStack := &Stack[int]{}
	intStack.Push(42)
	// intStack.Push("nope") // compile error: type safety kept

	p := Pair[string, int]{"age", 30}
	fmt.Println("pair:", p)

	words := []string{"go", "gopher", "rust", "ruby", "zig", "c"}
	byFirst := GroupBy(words, func(w string) string { return strings.ToUpper(w[:1]) })
	fmt.Println("grouped:", byFirst)

	set := NewSet("x", "y", "x")
	fmt.Println("set size:", len(set), "has y?", set.Has("y"), "has z?", set.Has("z"))
}

/*
TRY THIS
 1. Call MaxOf with a []bool. Read the error: bool doesn't satisfy cmp.Ordered.
 2. Write a generic `Queue[T]` with Enqueue / Dequeue.
 3. Write `Keys[K comparable, V any](m map[K]V) []K`.
 4. Add Union and Intersect methods to Set[T].
 5. Remove the `~` from `~int` in Number. Why does Sum([]Rupees{...}) stop compiling?
 6. Write a generic `Cache[K comparable, V any]` with Get(K) (V, bool) and Set(K, V).
*/
