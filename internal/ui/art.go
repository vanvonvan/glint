package ui

import (
	"github.com/hajimehoshi/ebiten/v2"

	"github.com/vanvonvan/glint/internal/level"
	"github.com/vanvonvan/glint/internal/optics"
)

// The icon and the banner are painted with the game's own pieces and light.

func artBoard(text string) *boardView {
	l, err := level.Parse(text)
	if err != nil {
		panic(err) // built in, so the tests rule this out
	}
	v := newBoardView(l.Board, l.Board.Trace(), true)
	v.settle()
	return v
}

// PaintIcon paints the app icon on a square image: red and green light making
// yellow. Like other macOS icons it leaves a margin around a rounded plate.
func PaintIcon(img *ebiten.Image) {
	n := float64(img.Bounds().Dx())
	s := n / 1024
	c := &canvas{img: img, scale: s, alpha: 1}
	img.Fill(hex(0x0F2527))
	v := artBoard(".. .. ..\nr> *y ..\n.. g^ ..\n")
	const cell = 4 // the middle one
	v.size = 720
	v.x, v.y = 556-1.5*v.size, 468-1.5*v.size
	m := v.middle(cell)
	v.glow.add(c, pt{-300, m.y}, m, v.size, 1, lightColors[optics.Red])
	v.glow.add(c, pt{m.x, 1324}, m, v.size, 1, lightColors[optics.Green])
	v.glow.halo(c, m, v.size*1.7, 1, lightColors[optics.Yellow])
	v.glow.flush(c)
	v.drawPiece(c, cell, v.board.Cells[cell])
	c.frame(104, 104, 816, 816, 182, 14, brass)
	mask := ebiten.NewImage(int(n), int(n))
	defer mask.Deallocate()
	(&canvas{img: mask, scale: s, alpha: 1}).box(100, 100, 824, 824, 186, hex(0xFFFFFF))
	img.DrawImage(mask, &ebiten.DrawImageOptions{Blend: ebiten.BlendDestinationIn})
}

// PaintBanner paints the game's name beside a solved bench, for any wide image.
func PaintBanner(img *ebiten.Image) {
	img.Fill(room)
	pw, ph := float64(img.Bounds().Dx()), float64(img.Bounds().Dy())
	const w, h = 1240, 400
	s := min(pw/w, ph/h)
	c := &canvas{img: img, scale: s, alpha: 1, dx: (pw/s - w) / 2, dy: (ph/s - h) / 2}
	c.text("Glint", 50, 222, 168, serif, left, chalk)
	c.text("Turn the mirrors, mix the light.", 58, 282, 27, sans, left, muted)
	b := artBoard(".. .. m/ .. *r\nw> .. pp .. *g\n.. .. m\\ .. *b\n")
	b.size = 112
	b.x, b.y = w-75-5*b.size, h/2-1.5*b.size
	b.draw(c)
}
