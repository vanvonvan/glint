package ui

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// App puts a Game in a window.
type App struct {
	g            *Game
	lastX, lastY int
	winW, winH   int
	fullscreen   bool
}

// Any smaller and the text gets hard to read.
const (
	minWindowW = 800
	minWindowH = 567
)

// NewApp sets up the window for g.
func NewApp(g *Game) *App {
	w, h := g.store.Settings.Width, g.store.Settings.Height
	if w < minWindowW || h < minWindowH {
		w, h = 1120, 760
	}
	ebiten.SetWindowTitle("Glint")
	ebiten.SetWindowSize(w, h)
	ebiten.SetWindowSizeLimits(minWindowW, minWindowH, -1, -1)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetWindowClosingHandled(true)
	ebiten.SetFullscreen(g.Fullscreen())
	return &App{g: g, winW: w, winH: h, fullscreen: g.Fullscreen()}
}

func (a *App) Update() error {
	// The green window button also changes full screen, so follow it.
	if full := ebiten.IsFullscreen(); full != a.fullscreen {
		a.fullscreen = full
		a.g.store.Settings.Fullscreen = full
	}
	if !a.fullscreen {
		a.winW, a.winH = ebiten.WindowSize()
	}

	x, y := ebiten.CursorPosition()
	in := Input{X: float64(x), Y: float64(y), Moved: x != a.lastX || y != a.lastY,
		Clicked: inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft),
		Held:    ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft),
		Keys:    inpututil.AppendJustPressedKeys(nil),
		Shift:   ebiten.IsKeyPressed(ebiten.KeyShift),
		Command: ebiten.IsKeyPressed(ebiten.KeyMeta) || ebiten.IsKeyPressed(ebiten.KeyControl)}
	a.lastX, a.lastY = x, y
	a.g.Step(in)

	if want := a.g.Fullscreen(); want != a.fullscreen {
		a.fullscreen = want
		ebiten.SetFullscreen(want)
	}
	if a.g.Quitting() || ebiten.IsWindowBeingClosed() {
		a.g.Close(a.winW, a.winH)
		return ebiten.Termination
	}
	return nil
}

func (a *App) Draw(screen *ebiten.Image) { a.g.Draw(screen) }

// LayoutF asks for every pixel the display has, so nothing is ever scaled up.
func (a *App) LayoutF(w, h float64) (float64, float64) {
	s := ebiten.Monitor().DeviceScaleFactor()
	w, h = math.Max(1, math.Ceil(w*s)), math.Max(1, math.Ceil(h*s))
	a.g.Resize(w, h)
	return w, h
}

func (a *App) Layout(w, h int) (int, int) { panic("LayoutF is used instead") }
