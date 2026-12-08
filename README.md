<p align="center">
  <img src="assets/banner.png" alt="Glint" width="100%">
</p>

<p align="center">
  <b>A desktop puzzle game about steering and mixing coloured light.</b><br>
  Click a mirror to turn it. Send the beams across the bench, let red and green meet to make
  yellow, and light every crystal in exactly its own colour.
</p>

<p align="center">
  <img alt="Go 1.27" src="https://img.shields.io/badge/Go-1.27-4fe3f0">
  <img alt="Ebitengine 2.10" src="https://img.shields.io/badge/Ebitengine-2.10-ffd23f">
  <img alt="macOS and Linux" src="https://img.shields.io/badge/macOS%20%7C%20Linux-ready%20to%20run-f25cd0">
  <img alt="48 levels, a daily puzzle and endless mode" src="https://img.shields.io/badge/Puzzles-48%20%2B%20daily%20%2B%20endless-3ddc6b">
  <img alt="License GPL-2.0-or-later" src="https://img.shields.io/badge/License-GPL--2.0--or--later-blue">
</p>

---

## The game

<p align="center">
  <img src="assets/win.png" alt="A solved puzzle with three lit crystals" width="100%">
</p>

<p align="center">
  <img src="assets/title.png" alt="The title screen" width="49%">
  <img src="assets/journey.png" alt="The journey, with a small picture of every level" width="49%">
  <img src="assets/lesson.png" alt="The first puzzle" width="49%">
  <img src="assets/help-colours.png" alt="How colours mix, and the keys" width="49%">
</p>

<p align="center">
  <sub>Taken by <code>tools/shot</code>, which plays the real game without a window.</sub>
</p>

## Features

- 🔦 **Light that behaves like light.** Red, green and blue travel on their own, so mixing beams,
  coloured glass and prisms all follow one simple rule.
- 🗺️ **A journey of 48 levels** in six chapters. Each chapter opens with a one-line lesson and adds one idea.
- 📅 **A daily puzzle**, the same for everybody, that gets harder from Monday to Sunday. Missed
  one? The last seven days stay open.
- ♾️ **Endless mode** in three strengths: gentle, tricky and fiendish.
- 🧮 **Every puzzle can be solved.** A solver checks each one, and finds the fewest turns it takes.
- 💡 **Hints that help from where you are**, not from the start. They cost the third star.
- 🎵 **Crystals that sing.** Each one adds a note, and a solved puzzle is a chord. Every sound is
  computed when the game starts; there are no audio files.
- 👁️ **Colour is never the only clue.** Dots show what each lamp, glass and crystal is made of. There is
  a setting for reduced motion, and everything works from the keyboard.
- 🖥️ **Sharp at any size**, from a small window to a full ultrawide screen.

## Download

Get the file for your computer from the [latest release](https://github.com/vanvonvan/glint/releases/latest).
There is nothing else to install.

| Computer | File |
|---|---|
| Mac, Apple Silicon or Intel, macOS 13 or newer | `Glint-…-macos.zip` |
| Linux, most PCs | `Glint-…-linux-x86_64.tar.gz` |
| Linux on ARM | `Glint-…-linux-arm64.tar.gz` |

**On a Mac**

1. Double-click the zip, and drag **Glint** to your Applications folder.
2. Open it. The first time, macOS says it can't check the app, because it isn't registered with Apple.
   Click **Done**.
3. Open **System Settings → Privacy & Security**, scroll down, and click **Open Anyway** next to Glint. You
   only do this once.

**On Linux**

```sh
tar xzf Glint-*-linux-*.tar.gz
cd Glint-*-linux-*/
./glint
```

Glint needs a desktop with OpenGL, which nearly all have. Without working sound it plays silently.

<sub>Tested on an Apple Silicon Mac, with the Intel version run through Rosetta, and on Debian 13 in a virtual
machine.</sub>

## Build it yourself

You need [Go](https://go.dev/dl) 1.27 or newer and `make`. On a Mac, `brew install go` and
`xcode-select --install` provide them.

```sh
git clone https://github.com/vanvonvan/glint.git
cd glint

make run                              # play without installing
make install                          # put Glint.app in /Applications (macOS)
make install APPDIR=~/Applications    # or somewhere else
```

To update, run `git pull` and `make install` again. Your progress is kept.

## How to play

Click a mirror to turn it. When every crystal gets exactly its own colour, the puzzle is solved.

| Piece | What it does |
|---|---|
| Lamp | Sends out light in one direction |
| Mirror | Bounces light off both sides |
| Splitter | Bounces half of the light, and lets half go straight on |
| Glass | Lets only its own colour through |
| Prism | Seen along the beam, red turns left, green goes straight on and blue turns right |
| Crystal | Needs exactly its colour. A broken ring around it shows the wrong colour it is getting |

A piece in a brass ring can be turned. One on a plate with four screws is bolted down.

Solve a puzzle in the fewest possible turns for three stars, or within three turns of that for two.

| Key | |
|---|---|
| Arrow keys, then Space | Choose a mirror and turn it |
| Z | Undo |
| R | Restart |
| H | Hint |
| M | Mute |
| F | Full screen |
| Esc | Menu, or back |

## Uninstall

On a Mac, drag Glint from Applications to the Trash, or run `make uninstall`. On Linux, delete the folder.

Your progress stays in `~/Library/Application Support/Glint` on a Mac and `~/.config/Glint` on Linux.
Delete that folder to forget it.

## How it works

**Light** is three bits, one each for red, green and blue, and mixing is a bitwise OR. `internal/optics`
follows each beam from cell to cell, and stops when it would bring a cell nothing new. That is why
even a ring of splitters can't trap it.

**The solver** lets light run until it meets a mirror it hasn't decided on, and tries both ways. It gives
up on a position as soon as a crystal gets a colour it doesn't want, because more light never takes
a colour away. Mirrors that no light reaches are never tried, so even the largest boards are quick.

**The generator** works backwards. It builds a lit board, puts crystals where light already falls, and
then turns the mirrors away. A board is kept only if the solver finds few ways to solve it and
enough work in doing so. It uses its own random numbers, so a date gives the same puzzle everywhere.

**Drawing** is all vector shapes at the screen's own resolution. Beams are drawn by a small shader that
keeps the brightest light at each pixel, so they join without seams. Pieces are painted again
only when they change.

Glint doesn't use the network. Progress is one JSON file, and a damaged one is set aside, not
deleted.

## Development

```sh
make test         # rules, solver, generator, progress, sound, and the whole journey played through the interface
make e2e          # start the finished program and play it with real clicks and keys
make check        # formatting, vet, tests with the race detector, and the level file
make levels       # generate the journey again after changing tools/levelgen
make dist         # make the downloads for a release (on macOS)
make screenshot   # take the README's pictures again
make art          # paint the icon, banner and social preview
```

The tests use temporary folders and never touch your progress. Set `GLINT_DATA` to a folder to make the
game itself keep its progress there.

## Project layout

```
main.go              starts the game
internal/optics      the light: pieces, beams and mixing
internal/level       level format, solver, generator and the journey
internal/play        one attempt at a puzzle: turns, undo, hints, stars
internal/store       saved progress and settings
internal/sound       the synthesiser
internal/ui          drawing, animation, screens and input
tools/               level generator, screenshots and art, end-to-end test
packaging/           scripts that make the Mac app and the downloads
assets/              README art and the app icon
```

## License

GPL-2.0-or-later, see [LICENSE](LICENSE).

The fonts, [Young Serif](https://github.com/noirblancrouge/YoungSerif) and
[Instrument Sans](https://github.com/Instrument/instrument-sans), are under the SIL Open Font License; see
`internal/ui/fonts`.
