package seeds

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	got, err := parse("# what these are\n\n1 2  3 # the first ones\n-4\n23\n")
	if err != nil || fmt.Sprint(got) != "[1 2 3 -4 23]" {
		t.Errorf("got %v, %v; want [1 2 3 -4 23]", got, err)
	}
	for text, want := range map[string]string{
		"1 2\n3 x4\n":     `line 2: "x4" is not a seed`,
		"1 2\n\n3 2\n":    "line 3: seed 2 is in the list twice",
		"# nothing yet\n": "there are no seeds in the list",
	} {
		if got, err := parse(text); err == nil || err.Error() != want {
			t.Errorf("%q: got %v, %v; want the error %q", text, got, err, want)
		}
	}
}

// The list in the file is one that can be read, and long enough to be
// worth running.
func TestList(t *testing.T) {
	seeds, err := List()
	if err != nil {
		t.Fatalf("seeds.txt: %v", err)
	}
	if len(seeds) < 10 {
		t.Errorf("seeds.txt has %d seeds, want 10 or more: %v", len(seeds), seeds)
	}
}

func TestChosen(t *testing.T) {
	list, err := List()
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		asked string
		known int64
		want  string
	}{
		{"", 23, "[23]"},
		{"7", 23, "[7]"},
		{"-7", 23, "[-7]"},
		{"list", list[0], fmt.Sprint(list)},
		{"list", 987654321, "seeds.txt does not have seed 987654321, which this test runs with by default"},
		{"all", 23, `MINIDRAW_SEED is "all": want a number, or "list" for the seeds of seeds.txt`},
		{"7 8", 23, `MINIDRAW_SEED is "7 8": want a number, or "list" for the seeds of seeds.txt`},
	} {
		got, err := chosen(c.asked, c.known)
		if said := fmt.Sprint(got); err != nil {
			if err.Error() != c.want {
				t.Errorf("asked %q: got the error %q, want %s", c.asked, err, c.want)
			}
		} else if said != c.want {
			t.Errorf("asked %q: got %s, want %s", c.asked, said, c.want)
		}
	}
}

// Each gives the test the numbers of its seed: the known one by default,
// the one asked for, or those of the list one after another, each under
// its own name.
func TestEach(t *testing.T) {
	first := func(seed int64) int64 { return rand.New(rand.NewSource(seed)).Int63() }
	list, err := List()
	if err != nil {
		t.Fatal(err)
	}
	var byList []string
	for _, seed := range list {
		byList = append(byList, fmt.Sprintf("TestEach/list/seed_%d %d", seed, first(seed)))
	}
	for _, c := range []struct {
		name, asked string
		want        []string
	}{
		{"default", "", []string{fmt.Sprintf("TestEach/default %d", first(list[0]))}},
		{"one", "99", []string{fmt.Sprintf("TestEach/one %d", first(99))}},
		{"list", "list", byList},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Setenv(Env, c.asked)
			var got []string
			Each(t, list[0], func(t *testing.T, rng *rand.Rand) {
				got = append(got, fmt.Sprintf("%s %d", t.Name(), rng.Int63()))
			})
			if strings.Join(got, "\n") != strings.Join(c.want, "\n") {
				t.Errorf("ran as\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(c.want, "\n"))
			}
		})
	}
}
