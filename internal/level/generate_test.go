package level

import (
	"strings"
	"testing"
	"time"

	"github.com/vanvonvan/glint/internal/optics"
)

// checkLevel holds every puzzle in the game to the same standard.
func checkLevel(t *testing.T, l *Level) Solution {
	t.Helper()
	if l.Name == "" {
		t.Error("a level has no name")
	}
	if l.Board.Solved() {
		t.Errorf("%s starts out solved", l.Name)
	}
	sol, ok := Solve(l.Board, 0)
	if !ok {
		t.Fatalf("%s can't be solved\n%s", l.Name, l.Format())
	}
	if len(sol.Turns) != l.Par {
		t.Errorf("%s: par is %d, but %d turns solve it", l.Name, l.Par, len(sol.Turns))
	}
	again, err := Parse(l.Format())
	if err != nil || again.Format() != l.Format() {
		t.Errorf("%s doesn't survive being saved and read: %v", l.Name, err)
	}
	return sol
}

func TestJourney(t *testing.T) {
	chapters := Journey()
	if len(chapters) != 6 {
		t.Fatalf("%d chapters, want 6", len(chapters))
	}
	names := map[string]bool{}
	for _, ch := range chapters {
		if len(ch.Levels) != 8 || ch.Name == "" || ch.About == "" {
			t.Errorf("chapter %q has %d levels, about %q", ch.Name, len(ch.Levels), ch.About)
		}
		for _, l := range ch.Levels {
			if sol := checkLevel(t, l); sol.Paths > 2 {
				t.Errorf("%s has %d solutions", l.Name, sol.Paths)
			}
			if names[l.Name] {
				t.Errorf("two levels are called %s", l.Name)
			}
			names[l.Name] = true
		}
	}
}

// A chapter must not use a piece before the chapter that explains it.
func TestJourneyTeachesPiecesInOrder(t *testing.T) {
	from := map[optics.Kind]int{optics.Splitter: 2, optics.Filter: 3, optics.Prism: 4}
	for c, ch := range Journey() {
		for _, l := range ch.Levels {
			for _, p := range l.Board.Cells {
				if c < from[p.Kind] {
					t.Errorf("%s uses piece %d before it is explained", l.Name, p.Kind)
				}
				if c == 0 && p.Kind == optics.Crystal && p.Color&(p.Color-1) != 0 {
					t.Errorf("%s mixes colours before that is explained", l.Name)
				}
			}
		}
		if c < 5 && ch.Levels[0].Hint == "" {
			t.Errorf("%s opens without a lesson", ch.Name)
		}
	}
}

func TestParseJourneyErrors(t *testing.T) {
	for text, want := range map[string]string{
		"name: Lost\n.. .. ..":            "before the first chapter",
		"== One | a\n\nname: X\n.. ?? ..": "unknown piece",
	} {
		if _, err := parseJourney(text); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("error = %v, want %q", err, want)
		}
	}
}

func TestEndless(t *testing.T) {
	for d := Gentle; d <= Fiendish; d++ {
		n := 12
		if testing.Short() {
			n = 2
		}
		for i := 1; i <= n; i++ {
			l := Endless(d, i)
			checkLevel(t, l)
			if l.Board.W != recipes[d].Size {
				t.Errorf("%s is %d wide", l.Name, l.Board.W)
			}
		}
	}
}

func TestSamePuzzleEveryTime(t *testing.T) {
	if Endless(Tricky, 5).Format() != Endless(Tricky, 5).Format() {
		t.Error("the same number gave two puzzles")
	}
	if Endless(Tricky, 5).Format() == Endless(Tricky, 6).Format() {
		t.Error("two numbers gave the same puzzle")
	}
}

func TestDaily(t *testing.T) {
	monday := time.Date(2026, 12, 7, 0, 5, 0, 0, time.UTC)
	for i := 0; i < 7; i++ {
		day := monday.AddDate(0, 0, i)
		l := Daily(day)
		checkLevel(t, l)
		if want := []int{6, 6, 7, 7, 7, 8, 8}[i]; l.Board.W != want {
			t.Errorf("%s is %d wide, want %d", l.Name, l.Board.W, want)
		}
	}
	// Only the local date matters, not the hour or the time zone.
	late := time.Date(2026, 12, 7, 23, 55, 0, 0, time.FixedZone("X", 9*3600))
	if Daily(monday).Format() != Daily(late).Format() {
		t.Error("the daily puzzle changed within the day")
	}
	if Daily(monday).Format() == Daily(monday.AddDate(0, 0, 7)).Format() {
		t.Error("two Mondays share a puzzle")
	}
}

// Everybody must get the same daily puzzle, whatever version they run. If this
// fails, a change to the generator has changed all daily and endless puzzles.
func TestDailyIsPinned(t *testing.T) {
	const want = `name: Tuesday 8 December
par: 5
.. .. .. *b m\ bv
.. .. m\ s/ .. m\
.. .. .. .. ## ..
m/ .. .. .. .. r<
*m .. .. m/ .. ..
m/ .. m\ .. ## ..
`
	if got := Daily(time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)).Format(); got != want {
		t.Errorf("the puzzle for 8 December 2026 changed to:\n%s", got)
	}
}

func TestRelaxesAnImpossibleRecipe(t *testing.T) {
	// No 4x4 board with two mirrors needs four turns.
	l := Generate(Recipe{Size: 4, Emitters: 1, Mirrors: 2, Crystals: 1, MinPar: 4, MaxPar: 4, MaxPaths: 1, MinWork: 1, MaxWork: 100}, 1)
	l.Name = "relaxed"
	checkLevel(t, l)
}
