// Lesson 19: Packages and modules
//
// Run:  go run ./19-packages-modules
//
// KEY IDEAS
//   - MODULE = a project, defined by go.mod at its root. Look at ../go.mod:
//         module learngo     <- the module path; prefix of every import path inside it
//         go 1.24            <- minimum Go version
//     Create one with:  go mod init github.com/you/project
//   - PACKAGE = one folder of .go files sharing a `package` name. One folder = one package.
//   - Import a package from your module with  <module path>/<folder>.
//   - Visibility is by first letter: Exported (Uppercase) vs unexported (lowercase).
//     There is no public/private keyword.
//   - Third-party packages:  go get github.com/some/pkg  adds them to go.mod and go.sum.
//     `go mod tidy` adds what's missing and removes what's unused.
//   - A folder named `internal` can only be imported by code in its parent tree.
//     Use it for code you don't want other projects to depend on.
//   - Common layout for a real app:
//         myapp/
//           go.mod
//           cmd/myapp/main.go     <- package main (small: wires things together)
//           internal/store/...    <- your private packages
//           pkg/...               <- (optional) packages meant for others to import
package main

import (
	"fmt"

	"learngo/19-packages-modules/greet" // <module>/<folder>

	// You can rename an import with an alias:
	str "strings"
)

func main() {
	g := greet.New("Namaste", true)
	fmt.Println(g.Greet("aNIKET"))
	fmt.Println(g.Greet("   "))

	calm := greet.New("", false) // falls back to greet.DefaultGreeting
	fmt.Println(calm.Greet("gopher"))

	fmt.Println("greetings so far:", greet.Calls())

	g.Greeting = "Hey" // exported field: allowed
	fmt.Println(g.Greet("world"))

	fmt.Println(str.ToUpper("aliased import works"))

	// Each of these fails to compile because the name is unexported. Uncomment to see:
	// fmt.Println(greet.callCount)
	// g.excited = false
	// greet.format("x")
}

/*
TRY THIS
 1. Uncomment the three unexported uses one at a time and read each error.
 2. Add a new file greet/farewell.go with an exported `func Bye(name string) string`
    and call it from here. Notice you didn't change any import.
 3. Create a new package `19-packages-modules/mathx` with `func Clamp(v, lo, hi int) int`
    and use it here.
 4. Move greet into `19-packages-modules/internal/greet` and update the import. It still
    works from here — but not from another module.
 5. Add a real dependency: `go get github.com/fatih/color` then import it and print
    coloured text. Look at what changed in go.mod and go.sum. Run `go mod tidy` after
    removing it.
 6. Run `go doc ./19-packages-modules/greet` and `go doc ./19-packages-modules/greet New`.
*/
