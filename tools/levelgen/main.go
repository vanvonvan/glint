// Command levelgen writes the journey's levels. The chapters open with lessons
// made by hand; the rest are generated, so the same run gives the same file.
//
//	go run ./tools/levelgen > internal/level/journey.txt
package main

import (
	"fmt"
	"log"
	"slices"

	"github.com/vanvonvan/glint/internal/level"
	"github.com/vanvonvan/glint/internal/optics"
)

type chapter struct {
	name, about string
	lessons     []string // made by hand
	names       []string // for the generated levels that follow
	first, last level.Recipe
}

var chapters = []chapter{
	{
		name: "First light", about: "Turn the mirrors",
		lessons: []string{`name: Good morning
hint: Click the mirror to turn it, and send the light into the crystal.
.. .. .. .. ..
r> .. .. m/ ..
.. .. .. .. ..
.. .. .. *r ..
.. .. .. .. ..
`, `name: Round the corner
hint: The small number under the board is the fewest turns it can take.
.. .. .. .. ..
.. m\ .. .. *g
.. .. .. .. ..
.. m/ .. .. g<
.. .. .. .. ..
`},
		names: []string{"Through the keyhole", "Long way home", "Corridor", "Two lamps", "Zigzag", "The usual suspects"},
		first: level.Recipe{Size: 5, Emitters: 1, Mirrors: 3, Crystals: 1, Decoys: 1, Walls: 1, MinPar: 2, MaxPar: 3, MaxPaths: 1, MinWork: 4, MaxWork: 4000},
		last:  level.Recipe{Size: 6, Emitters: 2, Mirrors: 7, Crystals: 2, Decoys: 2, Walls: 3, MinPar: 4, MaxPar: 6, MaxPaths: 1, MinWork: 16, MaxWork: 4000},
	},
	{
		name: "Where beams meet", about: "Mix two colours into one",
		lessons: []string{`name: Yellow
hint: Red and green light make yellow. This crystal needs both.
.. .. .. .. ..
r> .. .. m/ ..
.. .. .. .. ..
.. m\ .. *y ..
.. g^ .. .. ..
`},
		names: []string{"Crossroads", "Magenta", "A quiet argument", "Seaglass", "Both at once", "Rendezvous", "Three's company"},
		first: level.Recipe{Size: 5, Emitters: 2, Mirrors: 3, Crystals: 1, Mixed: 1, Decoys: 1, Walls: 1, MinPar: 2, MaxPar: 4, MaxPaths: 1, MinWork: 6, MaxWork: 4000},
		last:  level.Recipe{Size: 7, Emitters: 3, Mirrors: 8, Crystals: 2, Mixed: 1, Decoys: 2, Walls: 3, MinPar: 5, MaxPar: 7, MaxPaths: 1, MinWork: 24, MaxWork: 8000},
	},
	{
		name: "Half mirrors", about: "Send light two ways at once",
		lessons: []string{`name: Two ways
hint: Half of the light bounces off a splitter, and half goes straight through.
.. .. .. .. ..
r> .. s/ .. *r
.. .. .. .. ..
.. .. .. .. ..
.. .. *r .. ..
`},
		names: []string{"Fork in the road", "Echo", "Share and share alike", "Twins", "Delta", "Hall of mirrors", "Split decision"},
		first: level.Recipe{Size: 5, Emitters: 1, Mirrors: 3, Splitters: 1, Crystals: 2, Decoys: 1, Walls: 1, MinPar: 2, MaxPar: 4, MaxPaths: 2, MinWork: 8, MaxWork: 4000},
		last:  level.Recipe{Size: 7, Emitters: 2, Mirrors: 7, Splitters: 3, Crystals: 3, Mixed: 1, Decoys: 2, Walls: 3, MinPar: 5, MaxPar: 8, MaxPaths: 1, MinWork: 60, MaxWork: 12000},
	},
	{
		name: "Stained glass", about: "Take a colour out of the light",
		lessons: []string{`name: Only red
hint: Coloured glass lets only its own colour through.
.. .. .. .. ..
y> .. s/ |r m/
.. .. .. .. ..
.. .. *y .. *r
.. .. .. .. ..
`},
		names: []string{"Rose window", "Subtraction", "Bottle green", "Chapel", "Less is more", "Lead and colour", "Evensong"},
		first: level.Recipe{Size: 5, Emitters: 1, White: true, Mirrors: 3, Splitters: 1, Filters: 1, Crystals: 2, Decoys: 1, Walls: 1, MinPar: 2, MaxPar: 4, MaxPaths: 2, MinWork: 8, MaxWork: 4000},
		last:  level.Recipe{Size: 7, Emitters: 2, White: true, Mirrors: 7, Splitters: 2, Filters: 2, Crystals: 3, Mixed: 1, Decoys: 2, Walls: 3, Bolted: 1, MinPar: 5, MaxPar: 8, MaxPaths: 1, MinWork: 60, MaxWork: 12000},
	},
	{
		name: "Newton's window", about: "Break white light into colours",
		lessons: []string{`name: Rainbow
hint: In a prism, red turns left, green goes straight on and blue turns right.
.. .. m\ .. *r
.. .. .. .. ..
w> .. pp .. *g
.. .. .. .. ..
.. .. m/ .. *b
`},
		names: []string{"Woolsthorpe", "Spectrum", "Left, right, straight on", "Soap bubble", "Put it back together", "Oil on water", "Opticks"},
		first: level.Recipe{Size: 5, Emitters: 1, White: true, Mirrors: 4, Prisms: 1, Crystals: 2, Decoys: 1, Walls: 1, MinPar: 2, MaxPar: 4, MaxPaths: 2, MinWork: 8, MaxWork: 4000},
		last:  level.Recipe{Size: 7, Emitters: 2, White: true, Mirrors: 8, Splitters: 1, Prisms: 2, Crystals: 3, Mixed: 1, Decoys: 2, Walls: 3, Bolted: 1, MinPar: 5, MaxPar: 8, MaxPaths: 1, MinWork: 60, MaxWork: 12000},
	},
	{
		name: "The whole bench", about: "Everything together",
		names: []string{"Warm up", "Clockwork", "Orrery", "Lighthouse", "Cabinet of wonders", "Northern lights", "Masterpiece", "Good night"},
		first: level.Recipe{Size: 7, Emitters: 2, White: true, Mirrors: 6, Splitters: 1, Filters: 1, Prisms: 1, Crystals: 3, Mixed: 1, Decoys: 2, Walls: 3, MinPar: 5, MaxPar: 7, MaxPaths: 1, MinWork: 50, MaxWork: 12000},
		last:  level.Recipe{Size: 8, Emitters: 3, White: true, Mirrors: 10, Splitters: 3, Filters: 1, Prisms: 1, Crystals: 4, Mixed: 2, Decoys: 3, Walls: 4, Bolted: 1, MinPar: 8, MaxPar: 11, MaxPaths: 1, MinWork: 300, MaxWork: 40000},
	},
}

// blend returns the recipe for step i of n between two recipes.
func blend(a, b level.Recipe, i, n int) level.Recipe {
	mix := func(x, y int) int { return x + (y-x)*i/max(1, n-1) }
	return level.Recipe{
		Size: mix(a.Size, b.Size), Emitters: mix(a.Emitters, b.Emitters), White: a.White,
		Mirrors: mix(a.Mirrors, b.Mirrors), Splitters: mix(a.Splitters, b.Splitters),
		Filters: mix(a.Filters, b.Filters), Prisms: mix(a.Prisms, b.Prisms),
		Crystals: mix(a.Crystals, b.Crystals), Mixed: mix(a.Mixed, b.Mixed),
		Decoys: mix(a.Decoys, b.Decoys), Walls: mix(a.Walls, b.Walls), Bolted: mix(a.Bolted, b.Bolted),
		MinPar: mix(a.MinPar, b.MinPar), MaxPar: mix(a.MaxPar, b.MaxPar), MaxPaths: mix(a.MaxPaths, b.MaxPaths),
		MinWork: mix(a.MinWork, b.MinWork), MaxWork: mix(a.MaxWork, b.MaxWork),
	}
}

// suits keeps the names honest: a level called Magenta has a magenta crystal.
func suits(l *level.Level, name string) bool {
	want, ok := map[string]optics.Piece{
		"Magenta":      {Kind: optics.Crystal, Color: optics.Magenta},
		"Seaglass":     {Kind: optics.Crystal, Color: optics.Cyan},
		"Rose window":  {Kind: optics.Filter, Color: optics.Red},
		"Bottle green": {Kind: optics.Filter, Color: optics.Green},
		"Oil on water": {Kind: optics.Prism},
	}[name]
	return !ok || slices.Contains(l.Board.Cells, want)
}

func main() {
	fmt.Println("# Written by tools/levelgen. Change that, not this file.")
	for c, ch := range chapters {
		fmt.Printf("\n== %s | %s\n", ch.name, ch.about)
		for _, text := range ch.lessons {
			l, err := level.Parse(text)
			if err != nil {
				log.Fatalf("%s: %v", ch.name, err)
			}
			sol, ok := level.Solve(l.Board, 0)
			if !ok {
				log.Fatalf("%s: %s can't be solved", ch.name, l.Name)
			}
			l.Par = len(sol.Turns)
			fmt.Printf("\n%s", l.Format())
		}
		for i, name := range ch.names {
			var l *level.Level
			for n := uint64(0); l == nil || !suits(l, name); n++ {
				l = level.Generate(blend(ch.first, ch.last, i, len(ch.names)), uint64(c+1)<<32|n<<16|uint64(i+1))
			}
			l.Name = name
			fmt.Printf("\n%s", l.Format())
		}
	}
}
