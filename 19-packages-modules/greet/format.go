package greet

// A package can be split across several files. Everything here is visible to
// greet.go without any import, because they're the same package.

import "strings"

// format capitalises a name: "aNIKET" -> "Aniket". Unexported helper.
func format(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return "stranger"
	}
	return strings.ToUpper(name[:1]) + strings.ToLower(name[1:])
}
