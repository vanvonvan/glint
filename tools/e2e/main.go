// Command e2e tests the finished program from the outside. It starts the real
// game without a window, plays it with mouse clicks and keys, listens for its
// sounds, quits, and checks what was saved. The display must be awake.
//
//	go run ./tools/e2e
package main

import (
	"errors"
	"fmt"
	"log"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/exp/vmhost"

	"github.com/vanvonvan/glint/internal/store"
)

const width, height = 1120, 760

type host struct {
	game   *vmhost.GuestSession
	sounds int
	err    error
}

func (h *host) wait(ticks int) { h.game.AdvanceTicks(ticks) }

func (h *host) click(x, y float64) {
	h.game.MoveCursor(x, y)
	h.wait(2)
	h.game.PressMouseButton(ebiten.MouseButtonLeft)
	h.wait(2)
	h.game.ReleaseMouseButton(ebiten.MouseButtonLeft)
	h.wait(2)
}

func (h *host) key(k ebiten.Key) {
	h.game.PressKey(k)
	h.wait(2)
	h.game.ReleaseKey(k)
	h.wait(2)
}

func (h *host) frame() error {
	h.game.AdvanceFrame()
	if !h.game.WaitFrame() {
		return fmt.Errorf("the game stopped: %w", h.game.Err())
	}
	if !h.game.CompositeFrame() {
		return errors.New("the game drew nothing")
	}
	return nil
}

func (h *host) play() error {
	scale := ebiten.Monitor().DeviceScaleFactor()
	if err := h.game.SetOutsideScreen(ebiten.NewImage(int(width*scale), int(height*scale))); err != nil {
		return err
	}
	h.wait(60)
	if err := h.frame(); err != nil {
		return err
	}
	h.click(250, 379) // Start playing
	h.wait(60)
	// The first puzzle: one mirror, chosen with the arrows, turned with Space.
	h.key(ebiten.KeyRight)
	h.key(ebiten.KeySpace)
	h.wait(200)
	if err := h.frame(); err != nil {
		return err
	}
	h.key(ebiten.KeyEnter) // on to the second
	h.wait(60)
	h.key(ebiten.KeyM)
	if err := h.frame(); err != nil {
		return err
	}
	if h.sounds < 4 {
		return fmt.Errorf("heard %d sounds, want a button, a turn, a chime and a chord", h.sounds)
	}
	return nil
}

func (h *host) Update() error {
	h.err = h.play()
	if err := h.game.Close(); h.err == nil {
		h.err = err
	}
	return ebiten.Termination
}
func (h *host) Draw(*ebiten.Image)         {}
func (h *host) Layout(w, l int) (int, int) { return w, l }

func run() error {
	dir, err := os.MkdirTemp("", "glint") // short, because socket paths must be
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	ln, err := net.Listen("unix", filepath.Join(dir, "s"))
	if err != nil {
		return err
	}
	defer ln.Close()
	endpoint, err := vmhost.EndpointURLFromAddr(ln.Addr())
	if err != nil {
		return err
	}
	bin := filepath.Join(dir, "glint")
	if out, err := exec.Command("go", "build", "-tags", "ebitenginevmguest", "-o", bin, ".").CombinedOutput(); err != nil {
		return fmt.Errorf("building the game: %w\n%s", err, out)
	}
	cmd := exec.Command(bin)
	cmd.Env = append(os.Environ(), "EBITENGINE_VM_ENDPOINT="+endpoint, "GLINT_DATA="+dir)
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		return err
	}
	ended := make(chan error, 1)
	go func() { ended <- cmd.Wait() }()
	defer cmd.Process.Kill()

	if err := ln.(*net.UnixListener).SetDeadline(time.Now().Add(15 * time.Second)); err != nil {
		return err
	}
	conn, err := ln.Accept()
	if err != nil {
		return fmt.Errorf("the game didn't start: %w", err)
	}
	h := &host{}
	h.game, err = vmhost.NewGuestSession(conn, &vmhost.NewGuestSessionOptions{
		IdleTimeout:   15 * time.Second,
		OnAudioStream: func(*vmhost.GuestAudioStream) { h.sounds++ },
	})
	if err != nil {
		return err
	}
	ebiten.SetWindowVisible(false)
	if err := ebiten.RunGame(h); err != nil {
		return err
	}
	if h.err != nil {
		return h.err
	}
	select {
	case err := <-ended:
		if err != nil {
			return fmt.Errorf("the game ended badly: %w", err)
		}
	case <-time.After(15 * time.Second):
		return errors.New("the game doesn't end")
	}

	s, err := store.Open(filepath.Join(dir, "progress.json"))
	if err != nil {
		return err
	}
	if r := s.JourneyResult(0, 0); r != (store.Result{Stars: 3, Moves: 1}) {
		return fmt.Errorf("the first puzzle was saved as %+v", r)
	}
	if !s.Settings.Muted {
		return errors.New("muting wasn't saved")
	}
	return nil
}

func main() {
	log.SetFlags(0)
	if err := run(); err != nil {
		log.Fatal("FAIL: ", err)
	}
	fmt.Println("ok: started, played, heard, saved")
}
