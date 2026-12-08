// Command shot plays the real game without a window and saves pictures of it.
//
//	go run ./tools/shot -out assets            all scenes
//	go run ./tools/shot -out /tmp title win    just these
//	go run ./tools/shot -out assets -art       the icon, banner and social preview
package main

import (
	"flag"
	"fmt"
	"image"
	"image/png"
	"log"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/vanvonvan/glint/internal/sound"
	"github.com/vanvonvan/glint/internal/store"
	"github.com/vanvonvan/glint/internal/ui"
)

type silence struct{}

func (silence) Play(sound.ID, int) {}
func (silence) SetVolume(float64)  {}

type scene struct {
	name string
	new  bool // a player who has just started
	run  func(s ui.Script) error
}

// steps runs scripts until one fails.
func steps(fs ...func() error) error {
	for _, f := range fs {
		if err := f(); err != nil {
			return err
		}
	}
	return nil
}

func scenes() []scene {
	press := func(s ui.Script, ids ...string) error {
		for _, id := range ids {
			if err := s.Press(id); err != nil {
				return err
			}
			s.Wait(20)
		}
		s.Wait(90)
		return nil
	}
	level := func(s ui.Script, chapter, level, leave int) error {
		return steps(func() error {
			return press(s, "journey", fmt.Sprint("chapter", chapter), fmt.Sprint("level", chapter, "-", level))
		},
			func() error { return s.Solve(leave) }, func() error { s.Wait(150); return nil })
	}
	return []scene{
		{"title", false, func(s ui.Script) error { s.Wait(120); return nil }},
		{"title-new", true, func(s ui.Script) error { s.Wait(60); s.Type(ebiten.KeyDown); s.Wait(60); return nil }},
		{"lesson", true, func(s ui.Script) error { return press(s, "journey") }},
		{"journey", false, func(s ui.Script) error { return press(s, "journey") }},
		{"playing", false, func(s ui.Script) error { return level(s, 4, 7, 2) }},
		{"win", false, func(s ui.Script) error { return level(s, 4, 7, 0) }},
		{"hint", false, func(s ui.Script) error {
			return steps(func() error { return level(s, 3, 4, 3) }, func() error { return press(s, "hint") },
				func() error { s.Type(ebiten.KeyRight); s.Wait(17); return nil })
		}},
		{"fiendish", false, func(s ui.Script) error {
			return steps(func() error { return press(s, "endless", "endless2") }, s.Ready,
				func() error { return s.Solve(0) }, func() error { s.Wait(200); return nil })
		}},
		{"daily", false, func(s ui.Script) error { return press(s, "daily") }},
		{"endless", false, func(s ui.Script) error { return press(s, "endless") }},
		{"help", false, func(s ui.Script) error { return press(s, "help") }},
		{"help-colours", false, func(s ui.Script) error { return press(s, "help", "page") }},
		{"settings", false, func(s ui.Script) error { return press(s, "settings") }},
		{"erase", false, func(s ui.Script) error { return press(s, "settings", "erase") }},
		{"pause", false, func(s ui.Script) error {
			return steps(func() error { return level(s, 2, 3, 2) }, func() error { return press(s, "menu") })
		}},
	}
}

// veteran is a player part of the way through.
func veteran(s *store.Store, now time.Time) {
	for c := range 5 {
		for i := range 8 {
			if c < 4 || i < 4 {
				s.FinishJourney(c, i, store.Result{Stars: 3 - (i*c+i/3)%3, Moves: 9})
			}
		}
	}
	for d := 1; d < 6; d++ {
		s.FinishDaily(now.AddDate(0, 0, -d), store.Result{Stars: 1 + (d*2)%3, Moves: 8})
	}
	s.Endless = [3]int{14, 6, 0}
}

type host struct {
	out  string
	w, h int
	only []string
	art  bool
	err  error
}

func (h *host) shoot(sc scene) error {
	dir, err := os.MkdirTemp("", "glint")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	st, err := store.Open(filepath.Join(dir, "progress.json"))
	if err != nil {
		return err
	}
	now := time.Date(2026, 12, 8, 10, 0, 0, 0, time.Local)
	if !sc.new {
		veteran(st, now)
	}
	g := ui.New(st, silence{}, func() time.Time { return now }, nil)
	g.Resize(float64(h.w), float64(h.h))
	if err := sc.run(ui.Script{G: g}); err != nil {
		return fmt.Errorf("%s: %w", sc.name, err)
	}
	return h.save(sc.name, h.w, h.h, g.Draw)
}

func (h *host) save(name string, width, height int, draw func(*ebiten.Image)) error {
	img := ebiten.NewImage(width, height)
	defer img.Deallocate()
	draw(img)
	pix := image.NewRGBA(img.Bounds())
	img.ReadPixels(pix.Pix)
	f, err := os.Create(filepath.Join(h.out, name+".png"))
	if err != nil {
		return err
	}
	if err := png.Encode(f, pix); err != nil {
		return err
	}
	return f.Close()
}

func (h *host) paintArt() error {
	return steps(
		func() error { return h.save("icon", 1024, 1024, ui.PaintIcon) },
		func() error { return h.save("banner", 2400, 720, ui.PaintBanner) },
		func() error { return h.save("social-preview", 1280, 640, ui.PaintBanner) },
	)
}

func (h *host) Update() error {
	if h.art {
		h.err = h.paintArt()
		return ebiten.Termination
	}
	for _, sc := range scenes() {
		if len(h.only) > 0 && !slices.Contains(h.only, sc.name) {
			continue
		}
		if h.err = h.shoot(sc); h.err != nil {
			break
		}
	}
	return ebiten.Termination
}
func (h *host) Draw(*ebiten.Image)          {}
func (h *host) Layout(w, hh int) (int, int) { return w, hh }

func main() {
	h := &host{}
	flag.StringVar(&h.out, "out", "assets", "folder for the pictures")
	flag.IntVar(&h.w, "w", 1920, "width in pixels")
	flag.IntVar(&h.h, "h", 1200, "height in pixels")
	flag.BoolVar(&h.art, "art", false, "paint the icon, banner and social preview instead")
	flag.Parse()
	h.only = flag.Args()
	ebiten.SetWindowVisible(false)
	if err := ebiten.RunGame(h); err != nil {
		log.Fatal(err)
	}
	if h.err != nil {
		log.Fatal(h.err)
	}
}
