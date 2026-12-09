// Package seeds gives the tests that make up their own random cases the
// seeds to make them from.
//
// Such a test has one seed that it runs with by default. The file seeds.txt
// is the list of all the seeds that such tests have been run with, and
// every one of those tests passes with every seed in it:
//
//	MINIDRAW_SEED=list go test -v -timeout 30m -run 'TestRandomTidying|TestRandomKeysWith|TestRandomLanding|TestMarkTakesAStepBack' ./internal/...
//
// runs them all again, each seed as a test of its own, and
// MINIDRAW_SEED=7 runs them with seed 7 alone. A seed that is tried goes
// into seeds.txt, so that it is tried again the next time.
package seeds

import (
	_ "embed"
	"fmt"
	"math/rand"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
)

//go:embed seeds.txt
var file string

// Env is the name of the environment variable that says which seeds to
// run with: a number, or "list" for those of seeds.txt.
const Env = "MINIDRAW_SEED"

// List returns the seeds of seeds.txt in the order they are written in.
func List() ([]int64, error) {
	return parse(file)
}

// parse reads a list of seeds: numbers with space between them, and
// comments from a # to the end of the line.
func parse(text string) ([]int64, error) {
	var out []int64
	for n, line := range strings.Split(text, "\n") {
		line, _, _ = strings.Cut(line, "#")
		for _, word := range strings.Fields(line) {
			seed, err := strconv.ParseInt(word, 10, 64)
			if err != nil {
				return nil, fmt.Errorf("line %d: %q is not a seed", n+1, word)
			}
			if slices.Contains(out, seed) {
				return nil, fmt.Errorf("line %d: seed %d is in the list twice", n+1, seed)
			}
			out = append(out, seed)
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("there are no seeds in the list")
	}
	return out, nil
}

// Each runs a test of random cases with the seed it is known by, or with
// what MINIDRAW_SEED asks for: one seed, or every seed of the list, each
// as a subtest named after it. The list has to have the known seed in it.
func Each(t *testing.T, known int64, run func(t *testing.T, rng *rand.Rand)) {
	t.Helper()
	seeds, err := chosen(os.Getenv(Env), known)
	if err != nil {
		t.Fatal(err)
	}
	if len(seeds) == 1 {
		if seeds[0] != known {
			t.Logf("seed %d", seeds[0])
		}
		run(t, rand.New(rand.NewSource(seeds[0])))
		return
	}
	for _, seed := range seeds {
		t.Run(fmt.Sprintf("seed %d", seed), func(t *testing.T) {
			run(t, rand.New(rand.NewSource(seed)))
		})
	}
}

// chosen returns the seeds that a test known by one seed is to run with
// when MINIDRAW_SEED is asked.
func chosen(asked string, known int64) ([]int64, error) {
	switch asked {
	case "":
		return []int64{known}, nil
	case "list":
		seeds, err := List()
		if err != nil {
			return nil, fmt.Errorf("seeds.txt: %v", err)
		}
		if !slices.Contains(seeds, known) {
			return nil, fmt.Errorf("seeds.txt does not have seed %d, which this test runs with by default", known)
		}
		return seeds, nil
	}
	seed, err := strconv.ParseInt(asked, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("%s is %q: want a number, or \"list\" for the seeds of seeds.txt", Env, asked)
	}
	return []int64{seed}, nil
}
