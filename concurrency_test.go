//go:build integration

package integration

import (
	"bytes"
	"strings"
	"sync"
	"testing"

	"github.com/gloo-foo/fn"
	gloo "github.com/gloo-foo/framework"
)

// TestParallelInstances runs separate command instances concurrently, each on
// its own input, and checks every result is correct and isolated.
func TestParallelInstances(t *testing.T) {
	cases := map[string]string{
		"alpha\nbeta\ngamma": "ALPHA\nBETA\nGAMMA",
		"one\ntwo\nthree":    "ONE\nTWO\nTHREE",
		"red\ngreen\nblue":   "RED\nGREEN\nBLUE",
	}
	var wg sync.WaitGroup
	for in, want := range cases {
		wg.Go(func() {
			got, err := fn.Of(upper()).Lines([]byte(in))
			if err != nil {
				t.Errorf("in=%q: %v", in, err)
				return
			}
			if strings.Join(got, "\n") != want {
				t.Errorf("in=%q got=%q want=%q", in, got, want)
			}
		})
	}
	wg.Wait()
}

// TestReusableStatelessValue shares ONE stateless command value across many
// goroutines. With -race this proves stateless commands are reuse-safe.
func TestReusableStatelessValue(t *testing.T) {
	cmd := upper() // single shared value
	var wg sync.WaitGroup
	for range 50 {
		wg.Go(func() {
			got, err := fn.Of(cmd).Lines([]byte("go\nrust"))
			if err != nil {
				t.Errorf("execute: %v", err)
				return
			}
			if len(got) != 2 || got[0] != "GO" || got[1] != "RUST" {
				t.Errorf("got %q", got)
			}
		})
	}
	wg.Wait()
}

// TestReusableStatefulValue shares ONE stateful command value across goroutines.
// Each Execute must get its own counter, so every goroutine sees 1,2,3 — no
// cross-goroutine state leak.
func TestReusableStatefulValue(t *testing.T) {
	cmd := numberLines() // single shared value, per-Execute state
	want := []string{"1:a", "2:b", "3:c"}
	var wg sync.WaitGroup
	for range 50 {
		wg.Go(func() {
			got, err := fn.Of(cmd).Lines([]byte("a\nb\nc"))
			if err != nil {
				t.Errorf("execute: %v", err)
				return
			}
			if len(got) != len(want) {
				t.Errorf("got %q, want %q", got, want)
				return
			}
			for j := range want {
				if got[j] != want[j] {
					t.Errorf("got %q, want %q", got, want)
					return
				}
			}
		})
	}
	wg.Wait()
}

// TestParallelPipelines composes and runs pipelines concurrently.
func TestParallelPipelines(t *testing.T) {
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() {
			pipe := gloo.Pipe(upper(), numberLines())
			got, err := fn.Of(pipe).Lines([]byte("x\ny"))
			if err != nil {
				t.Errorf("execute: %v", err)
				return
			}
			if len(got) != 2 || got[0] != "1:X" || got[1] != "2:Y" {
				t.Errorf("got %q", got)
			}
		})
	}
	wg.Wait()
}

func BenchmarkSequential(b *testing.B) {
	input := bytes.Repeat([]byte("test line\n"), 1000)
	cmd := upper()
	for b.Loop() {
		_, _ = fn.Of(cmd).Bytes(input)
	}
}

func BenchmarkParallel(b *testing.B) {
	input := bytes.Repeat([]byte("test line\n"), 1000)
	cmd := upper()
	for b.Loop() {
		var wg sync.WaitGroup
		for range 4 {
			wg.Go(func() {
				_, _ = fn.Of(cmd).Bytes(input)
			})
		}
		wg.Wait()
	}
}
