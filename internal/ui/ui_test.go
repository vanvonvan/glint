package ui

import (
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/vanvonvan/glint/internal/level"
	"github.com/vanvonvan/glint/internal/optics"
	"github.com/vanvonvan/glint/internal/sound"
	"github.com/vanvonvan/glint/internal/store"
)

type recorder struct {
	played []sound.ID
	volume float64
}

func (r *recorder) Play(id sound.ID, step int) { r.played = append(r.played, id) }
func (r *recorder) SetVolume(v float64)        { r.volume = v }
func (r *recorder) count(id sound.ID) (n int) {
	for _, p := range r.played {
		if p == id {
			n++
		}
	}
	return n
}

// today is a Tuesday.
var today = time.Date(2026, 12, 8, 10, 0, 0, 0, time.Local)

type player struct {
	Script
	t    *testing.T
	ears *recorder
	path string
}

func start(t *testing.T) *player {
	t.Helper()
	path := filepath.Join(t.TempDir(), "progress.json")
	s, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	ears := &recorder{}
	return &player{Script{New(s, ears, func() time.Time { return today }, nil)}, t, ears, path}
}

func (p *player) press(ids ...string) {
	p.t.Helper()
	for _, id := range ids {
		if err := p.Press(id); err != nil {
			p.t.Fatal(err)
		}
	}
}

func (p *player) solve() {
	p.t.Helper()
	if err := p.Solve(0); err != nil {
		p.t.Fatal(err)
	}
	p.Wait(200)
	if !p.puzzle().done() {
		p.t.Fatalf("%s isn't won", p.puzzle().s.Level.Name)
	}
}

func (p *player) ready() {
	p.t.Helper()
	if err := p.Ready(); err != nil {
		p.t.Fatal(err)
	}
}

func (p *player) puzzle() *playing {
	p.t.Helper()
	s, ok := p.G.top().(*playing)
	if !ok {
		p.t.Fatalf("a %T is on screen, not a puzzle", p.G.top())
	}
	return s
}

func (p *player) click(cell int) {
	m := p.puzzle().v.middle(cell)
	p.ClickAt(m.x, m.y)
}

func (p *player) widget(id string) widget {
	p.t.Helper()
	for _, w := range p.G.top().widgets(p.G) {
		if w.id == id {
			return w
		}
	}
	p.t.Fatalf("there is no %q on the %T", id, p.G.top())
	return widget{}
}

func (p *player) saved() *store.Store {
	p.t.Helper()
	s, err := store.Open(p.path)
	if err != nil {
		p.t.Fatal(err)
	}
	return s
}

func TestFirstMinutes(t *testing.T) {
	p := start(t)
	if l := p.widget("journey").label; l != "Start playing" {
		t.Errorf("a new player is offered %q", l)
	}
	p.press("journey")
	if n := p.puzzle().s.Level.Name; n != "Good morning" {
		t.Errorf("the first puzzle is %s", n)
	}
	p.solve()
	if r := p.saved().JourneyResult(0, 0); r != (store.Result{Stars: 3, Moves: 1}) {
		t.Errorf("saved %+v", r)
	}
	p.press("next")
	if n := p.puzzle().s.Level.Name; n != "Round the corner" {
		t.Errorf("the second puzzle is %s", n)
	}
	p.press("leave")
	if w := p.widget("journey"); w.label != "Journey" || w.sub != "1 of 48 solved" {
		t.Errorf("back on the title: %q, %q", w.label, w.sub)
	}
}

func TestPlayWithKeyboardOnly(t *testing.T) {
	p := start(t)
	p.Type(ebiten.KeyDown, ebiten.KeyEnter) // the first press shows the focus
	if p.puzzle().s.Level.Name != "Good morning" {
		t.Fatal("Enter didn't start the game")
	}
	p.Type(ebiten.KeyRight, ebiten.KeySpace)
	p.Wait(200)
	if !p.puzzle().done() {
		t.Fatal("Space didn't turn the mirror")
	}
	p.Type(ebiten.KeySpace)
	if p.puzzle().s.Level.Name != "Round the corner" {
		t.Error("Space didn't go on to the next puzzle")
	}
	p.Type(ebiten.KeyEscape)
	if _, ok := p.G.top().(*pause); !ok {
		t.Error("Esc didn't pause")
	}
	p.Type(ebiten.KeyEscape)
	p.puzzle()
}

// The arrow keys must be able to reach every mirror of every level.
func TestArrowsReachEveryMirror(t *testing.T) {
	p := start(t)
	for c, ch := range p.G.chapters {
		for i, l := range ch.Levels {
			p.G.startJourney(c, i)
			p.Wait(1)
			v := p.puzzle().v
			cells := l.Board.Turnables()
			seen := map[int]bool{cells[0]: true}
			for todo := []int{cells[0]}; len(todo) > 0; todo = todo[1:] {
				for _, k := range []ebiten.Key{ebiten.KeyUp, ebiten.KeyDown, ebiten.KeyLeft, ebiten.KeyRight} {
					v.cursor = todo[0]
					p.puzzle().move(k)
					if !seen[v.cursor] {
						seen[v.cursor] = true
						todo = append(todo, v.cursor)
					}
				}
			}
			if len(seen) != len(cells) {
				t.Errorf("%s: the keys reach %d of %d mirrors", l.Name, len(seen), len(cells))
			}
		}
	}
}

func TestUndoRestartAndHint(t *testing.T) {
	p := start(t)
	p.G.startJourney(0, 7)
	p.Wait(1)
	s := p.puzzle().s
	cells := s.Board.Turnables()
	for _, id := range []string{"undo", "restart"} {
		if !p.widget(id).off {
			t.Errorf("%s can be used before the first turn", id)
		}
	}
	p.click(cells[0])
	p.click(cells[1])
	p.Type(ebiten.KeyZ)
	if s.Moves() != 1 {
		t.Errorf("%d turns after undo, want 1", s.Moves())
	}
	p.press("undo")
	if s.Moves() != 0 || !slices.Equal(s.Board.Cells, s.Level.Board.Cells) {
		t.Error("undo didn't go back to the start")
	}
	p.click(cells[2])
	p.Type(ebiten.KeyR)
	if s.Moves() != 0 {
		t.Error("R didn't restart")
	}
	p.press("hint")
	hint := p.puzzle().v.hint
	p.Type(ebiten.KeyH)
	if hint < 0 || p.puzzle().v.hint != hint || s.Hints != 1 {
		t.Errorf("hint at %d, then %d, counted %d times", hint, p.puzzle().v.hint, s.Hints)
	}
	p.click(hint)
	if p.puzzle().v.hint != -1 {
		t.Error("the hint stays after it was followed")
	}
	p.solve()
	if s.Stars() != 2 || !strings.Contains(p.puzzle().verdict(), "hint") {
		t.Errorf("%d stars, %q", s.Stars(), p.puzzle().verdict())
	}
}

func TestClicksThatDoNothing(t *testing.T) {
	p := start(t)
	p.G.startJourney(3, 7) // has a bolted piece
	p.Wait(1)
	s := p.puzzle().s
	bolted := slices.IndexFunc(s.Board.Cells, func(c optics.Piece) bool { return c.Fixed })
	empty := slices.IndexFunc(s.Board.Cells, func(c optics.Piece) bool { return c.Kind == optics.Empty })
	if bolted < 0 {
		t.Fatal("the level has no bolted piece any more")
	}
	p.click(bolted)
	if s.Moves() != 0 || p.ears.count(sound.Refuse) != 1 || p.puzzle().v.cells[bolted].nudge == 0 {
		t.Error("a bolted piece should shake and refuse")
	}
	p.click(empty)
	p.ClickAt(5, 300)
	if s.Moves() != 0 || p.ears.count(sound.Refuse) != 1 {
		t.Error("clicking on nothing did something")
	}
	p.solve()
	moves := s.Moves()
	p.click(s.Board.Turnables()[0])
	if s.Moves() != moves {
		t.Error("the board still turns after winning")
	}
}

func TestSounds(t *testing.T) {
	p := start(t)
	p.press("journey")
	p.ears.played = nil
	p.solve()
	if !slices.Equal(p.ears.played, []sound.ID{sound.Turn, sound.Chime, sound.Win}) {
		t.Errorf("heard %v", p.ears.played)
	}
}

func TestPlayAgain(t *testing.T) {
	p := start(t)
	p.press("journey")
	p.solve()
	p.press("again")
	if p.puzzle().done() || p.puzzle().s.Moves() != 0 {
		t.Fatal("it didn't start over")
	}
	p.solve()
}

func TestWholeJourney(t *testing.T) {
	p := start(t)
	p.press("journey")
	for n := 0; n < 48; n++ {
		p.solve()
		if n == 47 {
			if !strings.Contains(p.puzzle().verdict(), "whole journey") {
				t.Errorf("the end is met with %q", p.puzzle().verdict())
			}
		}
		p.press("next")
	}
	if _, ok := p.G.top().(*journey); !ok {
		t.Errorf("the journey ends on a %T", p.G.top())
	}
	s := p.saved()
	for c := range 6 {
		if solved, stars := s.ChapterSolved(c, 8); solved != 8 || stars != 24 {
			t.Errorf("chapter %d: %d solved, %d stars", c+1, solved, stars)
		}
	}
}

func TestLockedChapters(t *testing.T) {
	p := start(t)
	p.G.store.FinishJourney(0, 0, store.Result{Stars: 1, Moves: 5})
	p.press("journey")
	w := p.widget("chapter1")
	if !w.off || w.sub != "Opens after 4 more in chapter 1" {
		t.Errorf("chapter 2: off %v, %q", w.off, w.sub)
	}
	p.press("chapter1")
	if j := p.G.top().(*journey); j.chapter != 0 || p.ears.count(sound.Refuse) != 1 {
		t.Error("a locked chapter opened")
	}
	// Solving the last level with the next chapter still shut leads to the list.
	p.press("level0-7")
	p.solve()
	p.press("next")
	if _, ok := p.G.top().(*journey); !ok {
		t.Errorf("went on to a %T", p.G.top())
	}
	for i := 1; i < 5; i++ {
		p.G.store.FinishJourney(0, i, store.Result{Stars: 1, Moves: 5})
	}
	p.press("chapter1", "level1-0")
	if p.puzzle().s.Level.Name != "Yellow" {
		t.Error("chapter 2 didn't open")
	}
}

func TestDaily(t *testing.T) {
	p := start(t)
	p.G.store.FinishDaily(today.AddDate(0, 0, -1), store.Result{Stars: 1, Moves: 9})
	p.press("daily")
	if w := p.widget("day0"); w.label != "Today" || w.sub != "Gentle" {
		t.Errorf("today: %q %q", w.label, w.sub)
	}
	p.press("day0")
	p.ready()
	if n := p.puzzle().s.Level.Name; n != "Tuesday 8 December" {
		t.Errorf("today's puzzle is %s", n)
	}
	p.solve()
	if v := p.puzzle().verdict(); !strings.Contains(v, "2 days in a row") {
		t.Errorf("verdict: %q", v)
	}
	if p.saved().DailyResult(today).Stars != 3 {
		t.Error("the daily result wasn't saved")
	}
	p.press("next")
	if w := p.widget("day0"); w.stars != 3 {
		t.Errorf("the list shows %d stars", w.stars)
	}
	p.press("back")
	if w := p.widget("daily"); w.sub != "Solved today" {
		t.Errorf("the title says %q", w.sub)
	}
}

func TestEndless(t *testing.T) {
	p := start(t)
	p.press("endless", "endless0")
	for n := 1; n <= 3; n++ {
		p.ready()
		if name := p.puzzle().s.Level.Name; name != fmt.Sprint("Gentle ", n) {
			t.Errorf("puzzle %d is %s", n, name)
		}
		p.solve()
		p.press("next")
	}
	if p.saved().Endless != [3]int{3, 0, 0} {
		t.Errorf("saved %v", p.saved().Endless)
	}
	p.press("leave")
	if w := p.widget("endless0"); w.sub != "3 solved" {
		t.Errorf("the list says %q", w.sub)
	}
}

func TestLeavingWhileAPuzzleIsMade(t *testing.T) {
	p := start(t)
	p.press("endless", "endless2")
	p.Type(ebiten.KeyZ, ebiten.KeyR, ebiten.KeyH, ebiten.KeySpace, ebiten.KeyUp) // must not crash
	p.G.pop()
	p.Wait(5)
	if _, ok := p.G.top().(*endlessList); !ok {
		t.Errorf("ended up on a %T", p.G.top())
	}
}

func TestVolume(t *testing.T) {
	p := start(t)
	p.press("settings")
	w := p.widget("volume")
	at := func(v float64) Input {
		return Input{X: (w.x + w.w - sliderW + v*sliderW/10) * p.G.scale, Y: (w.y + w.h/2) * p.G.scale, Moved: true}
	}
	in := at(2)
	in.Clicked, in.Held = true, true
	p.G.Step(in)
	if p.G.store.Settings.Volume != 2 {
		t.Errorf("a click at 2 gave %d", p.G.store.Settings.Volume)
	}
	in = at(25) // drag past the end
	in.Held = true
	p.G.Step(in)
	if p.G.store.Settings.Volume != 10 || p.ears.volume != 1 {
		t.Errorf("dragging gave %d, %.2f", p.G.store.Settings.Volume, p.ears.volume)
	}
	p.G.Step(at(5)) // let go
	if p.G.store.Settings.Volume != 10 {
		t.Error("the slider moves after letting go")
	}
	p.G.focus, p.G.showFocus = "volume", true
	p.Type(ebiten.KeyLeft, ebiten.KeyLeft, ebiten.KeyRight)
	if p.saved().Settings.Volume != 9 {
		t.Errorf("the arrow keys gave %d", p.saved().Settings.Volume)
	}
	p.press("mute")
	if !p.saved().Settings.Muted || p.ears.volume != 0 {
		t.Error("mute doesn't silence the game")
	}
	p.Type(ebiten.KeyM)
	if p.saved().Settings.Muted || p.ears.volume == 0 {
		t.Error("M doesn't bring the sound back")
	}
}

func TestSwitches(t *testing.T) {
	p := start(t)
	p.press("settings", "motion", "full")
	if s := p.saved().Settings; !s.ReduceMotion || !s.Fullscreen || !p.G.Fullscreen() {
		t.Errorf("%+v", s)
	}
	p.Type(ebiten.KeyF)
	if p.G.Fullscreen() {
		t.Error("F doesn't leave full screen")
	}
	p.press("back", "journey")
	p.solve() // with reduced motion
}

func TestErase(t *testing.T) {
	p := start(t)
	p.press("journey")
	p.solve()
	p.press("leave", "settings", "erase", "no")
	if n, _ := p.G.solved(); n != 1 {
		t.Fatal("progress is gone although the player kept it")
	}
	p.press("erase")
	p.Type(ebiten.KeyEscape)
	if n, _ := p.G.solved(); n != 1 {
		t.Fatal("Esc erased the progress")
	}
	p.press("erase", "yes")
	if n, _ := p.G.solved(); n != 0 || len(p.saved().Journey) != 0 {
		t.Error("the progress is still there")
	}
	if p.widget("journey").label != "Start playing" || p.G.notice == "" {
		t.Error("the player isn't told, or isn't back at the start")
	}
}

func TestPauseMenu(t *testing.T) {
	p := start(t)
	p.G.startJourney(0, 7)
	p.Wait(1)
	s := p.puzzle().s
	p.click(s.Board.Turnables()[0])
	p.press("menu", "help", "page", "page", "back", "settings", "back", "resume")
	if s.Moves() != 1 || p.puzzle().s != s {
		t.Error("looking around changed the puzzle")
	}
	p.press("menu", "restart")
	if p.puzzle().s.Moves() != 0 {
		t.Error("restart from the menu did nothing")
	}
	p.press("menu", "leave")
	if _, ok := p.G.top().(*title); !ok {
		t.Errorf("left for a %T", p.G.top())
	}
}

func TestQuit(t *testing.T) {
	p := start(t)
	for range 5 {
		p.Type(ebiten.KeyEscape)
	}
	if p.G.Quitting() {
		t.Error("Esc on the title quits, which is easy to do by accident")
	}
	p.press("quit")
	if !p.G.Quitting() {
		t.Error("Quit doesn't")
	}
	p = start(t)
	p.G.Step(Input{Keys: []ebiten.Key{ebiten.KeyQ}, Command: true})
	if !p.G.Quitting() {
		t.Error("Cmd+Q doesn't quit")
	}
	p.G.Close(1000, 800)
	if s := p.saved().Settings; s.Width != 1000 || s.Height != 800 {
		t.Errorf("window size saved as %d x %d", s.Width, s.Height)
	}
}

func TestTitleToy(t *testing.T) {
	p := start(t)
	p.Wait(100)
	if len(p.ears.played) != 0 {
		t.Error("the title makes noise by itself")
	}
	v := p.G.top().(*title).v
	m := v.middle(v.board.Turnables()[0])
	p.ClickAt(m.x, m.y)
	if p.ears.count(sound.Turn) != 1 || v.board.Solved() {
		t.Error("the board on the title can't be played with")
	}
	p.Wait(60) // long enough for the crystal to go dark
	p.ClickAt(m.x, m.y)
	p.Wait(100)
	if !v.allShining() || p.ears.count(sound.Chime) == 0 {
		t.Error("turning the mirror back doesn't light the crystal")
	}
}

func TestProblemsAreShown(t *testing.T) {
	s, _ := store.Open(filepath.Join(t.TempDir(), "p"))
	g := New(s, &recorder{}, time.Now, errors.New("Something happened."))
	if g.notice != "Something happened." {
		t.Errorf("notice = %q", g.notice)
	}
}

// screens opens every screen of the game in turn.
func screens(p *player, look func(name string)) {
	for c := range 5 {
		for i := range 8 {
			p.G.store.FinishJourney(c, i, store.Result{Stars: 2, Moves: 9})
		}
	}
	open := func(name string, ids ...string) {
		p.G.show(newTitle(p.G))
		p.press(ids...)
		p.Wait(2)
		look(name)
	}
	open("title")
	for c := range 6 {
		open(fmt.Sprint("journey ", c), "journey", fmt.Sprint("chapter", c))
	}
	open("daily", "daily")
	open("endless", "endless")
	open("help", "help")
	open("colours", "help", "page")
	open("settings", "settings")
	open("erase", "settings", "erase")
	open("puzzle", "journey", "chapter0", "level0-0")
	p.solve()
	look("won")
	p.press("menu")
	look("pause")
}

func TestLayoutAtManySizes(t *testing.T) {
	for _, size := range [][2]float64{{800, 567}, {1120, 760}, {2880, 1800}, {3440, 1440}, {900, 1600}} {
		p := start(t)
		p.G.Resize(size[0], size[1])
		screens(p, func(name string) {
			ws := p.G.top().widgets(p.G)
			for i, a := range ws {
				if a.x < 0 || a.y < 0 || a.x+a.w > p.G.w || a.y+a.h > p.G.h {
					t.Errorf("%v, %s: %s is off the screen", size, name, a.id)
				}
				for _, b := range ws[i+1:] {
					if a.x < b.x+b.w && b.x < a.x+a.w && a.y < b.y+b.h && b.y < a.y+a.h {
						t.Errorf("%v, %s: %s and %s overlap", size, name, a.id, b.id)
					}
					if a.id == b.id {
						t.Errorf("%s: two widgets are called %s", name, a.id)
					}
				}
			}
		})
	}
}

// Every widget must be within reach of the arrow keys and of Tab.
func TestKeyboardReachesEverything(t *testing.T) {
	p := start(t)
	screens(p, func(name string) {
		ws := p.G.top().widgets(p.G)
		usable := 0
		for _, w := range ws {
			if !w.off {
				usable++
			}
		}
		for _, shift := range []bool{false, true} {
			p.G.focus, p.G.showFocus = "", true
			seen := map[string]bool{}
			for range ws {
				at := slices.IndexFunc(ws, func(w widget) bool { return w.id == p.G.focus })
				p.G.tab(ws, at, shift)
				seen[p.G.focus] = true
			}
			if len(seen) != usable {
				t.Errorf("%s: Tab reaches %d of %d (shift %v)", name, len(seen), usable, shift)
			}
		}
	})
}

func TestTextFits(t *testing.T) {
	fits := func(s string, size float64, f font, room float64) {
		t.Helper()
		if w := textWidth(s, size, f); w > room {
			t.Errorf("%q is %.0f wide, but has %.0f", s, w, room)
		}
	}
	p := start(t)
	screens(p, func(name string) {
		for _, w := range p.G.top().widgets(p.G) {
			switch w.kind {
			case row, toggle, slider:
				end := textWidth(w.sub, 16, sans)
				if w.kind == slider {
					end = sliderW
				}
				fits(w.label, min(27, w.h*0.60), serif, w.w-end-20)
			case plaque:
				fits(w.label, 18, bold, w.w-24)
			case tool:
				fits(w.label, 16, sans, w.w-40)
			case tabItem:
				fits(w.label, 18.5, serif, w.w-70)
				fits(w.sub, 14, sans, w.w-30)
			}
		}
	})
	for _, ch := range p.G.chapters {
		for _, l := range ch.Levels {
			fits(l.Hint, 16.5, sans, minW-60)
			fits(l.Name, 27, serif, minW-400)
			if n := len(textLines(l.Name, tileW-8, 14.5, sans)); n > 2 {
				t.Errorf("%s takes %d lines", l.Name, n)
			}
		}
	}
	fits("Solved in 100 turns. That was the whole journey. Every crystal is shining.", 17, sans, minW-150)
	fits("Solved in 100 turns, the fewest possible. A hint costs the third star.", 17, sans, minW-150)
	for _, l := range newHelp(p.G).lessons {
		fits(l.name, 20, serif, 135)
		if n := len(textLines(l.text, 132, 14.5, sans)); n > 5 {
			t.Errorf("the lesson on %s takes %d lines", l.name, n)
		}
	}
}

func TestLessonsShowWhatTheySay(t *testing.T) {
	for _, l := range newHelp(start(t).G).lessons {
		if solved := l.v.board.Solved(); solved != (l.name != "Crystal") {
			t.Errorf("%s: solved = %v", l.name, solved)
		}
	}
}

func TestShade(t *testing.T) {
	for m := optics.Red; m <= optics.White; m++ {
		in := [3]float64{float64(m & 1), float64(m >> 1 & 1), float64(m >> 2 & 1)}
		if c, k := shade(in); c != lightColors[m] || k != 1 {
			t.Errorf("%s is drawn as %v", m, c)
		}
	}
	if _, k := shade([3]float64{}); k != 0 {
		t.Error("no light is drawn")
	}
}

// What is drawn must end up where the rules say, whatever happened before.
func TestAnimationSettlesOnTheTruth(t *testing.T) {
	for _, calm := range []bool{false, true} {
		l := level.Endless(level.Tricky, 1)
		b := l.Board.Clone()
		v := newBoardView(b, b.Trace(), calm)
		for n := range 60 { // turn things faster than the light can follow
			cell := b.Turnables()[n*7%len(b.Turnables())]
			b.Turn(cell)
			v.turn(cell, n%3 == 0, b.Trace())
			v.update()
		}
		for range 300 {
			v.update()
		}
		light := b.Trace()
		for i, p := range b.Cells {
			for d := range 4 {
				for k := range 3 {
					if got, want := v.cells[i].in[d].now[k], float64(light[i].In[d]>>k&1); got-want > 0.01 || want-got > 0.01 {
						t.Fatalf("cell %d shows %.2f light, want %v", i, got, want)
					}
				}
			}
			if p.Turnable() {
				turns := (v.cells[i].angle - leanAngle(p.Back)) / 3.14159265
				if off := turns - float64(int(turns+1000.5)-1000); off > 0.01 || off < -0.01 {
					t.Errorf("mirror %d rests at the wrong angle (%.3f half turns off)", i, off)
				}
			}
		}
	}
}

func TestLightShaderCompiles(t *testing.T) {
	if _, err := ebiten.NewShader(lightSource); err != nil {
		t.Fatal(err)
	}
}
