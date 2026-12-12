// Package greet is a tiny library package used by lesson 19.
//
// A package is a folder of .go files that all start with the same `package` line.
// Its import path is: <module path from go.mod>/<folder>
// Here that is: learngo/19-packages-modules/greet
//
// The comment right above `package` is the package documentation.
// Try:  go doc ./19-packages-modules/greet
package greet

// DefaultGreeting is exported (capital D): other packages can use greet.DefaultGreeting.
const DefaultGreeting = "Hello"

// callCount is unexported (lowercase): only code inside package greet can touch it.
var callCount int

// Greeter builds greetings. Exported type with one exported and one unexported field.
type Greeter struct {
	Greeting string // exported field
	excited  bool   // unexported field: set through the constructor or a method
}

// New is the conventional constructor name when a package has one main type.
// Callers write greet.New(...), which reads nicely.
func New(greeting string, excited bool) *Greeter {
	if greeting == "" {
		greeting = DefaultGreeting
	}
	return &Greeter{Greeting: greeting, excited: excited}
}

// Greet returns a greeting for name.
func (g *Greeter) Greet(name string) string {
	callCount++
	return g.Greeting + ", " + format(name) + g.punctuation()
}

// punctuation is an unexported method: an internal helper.
func (g *Greeter) punctuation() string {
	if g.excited {
		return "!"
	}
	return "."
}

// Calls reports how many greetings were made. This is how you expose private state read-only.
func Calls() int { return callCount }
