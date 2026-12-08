// Glint is a puzzle game about steering and mixing coloured light.
package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/vanvonvan/glint/internal/sound"
	"github.com/vanvonvan/glint/internal/store"
	"github.com/vanvonvan/glint/internal/ui"
)

// version is set by the Makefile.
var version = "dev"

func main() {
	show := flag.Bool("version", false, "print the version and exit")
	flag.Usage = func() {
		fmt.Fprint(os.Stderr, "Glint is a puzzle game. Run it without options to play.\n\n")
		flag.PrintDefaults()
	}
	flag.Parse()
	if *show {
		fmt.Println("Glint", version)
		return
	}

	path, err := store.Path()
	if err != nil {
		fmt.Fprintln(os.Stderr, "Glint can't find a folder for your progress, so it won't be saved:", err)
	}
	progress, problem := store.Open(path)
	app := ui.NewApp(ui.New(progress, sound.NewSpeaker(), time.Now, problem))
	if err := ebiten.RunGame(app); err != nil {
		fmt.Fprintln(os.Stderr, "Glint had to stop:", err)
		os.Exit(1)
	}
}
