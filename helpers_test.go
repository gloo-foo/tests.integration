//go:build integration

package integration

import (
	"bytes"
	"strconv"

	gloo "github.com/gloo-foo/framework"
	"github.com/gloo-foo/framework/patterns"
)

// upper is a stateless command that upper-cases each line. Stateless commands
// are safe to reuse across goroutines.
func upper() gloo.Command[[]byte, []byte] {
	return patterns.Map(func(line []byte) ([]byte, error) {
		return bytes.ToUpper(line), nil
	})
}

// numberLines is a stateful command: a fresh "n:line" counter per Execute. The
// per-Execute state is what makes a single value reusable across goroutines.
func numberLines() gloo.Command[[]byte, []byte] {
	return patterns.StatefulMap(func() func([]byte) ([]byte, error) {
		n := 0
		return func(line []byte) ([]byte, error) {
			n++
			return []byte(strconv.Itoa(n) + ":" + string(line)), nil
		}
	})
}
