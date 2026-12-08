// Package sound makes Glint's sounds. Nothing is recorded: every sound is
// computed when the game starts.
package sound

// ID names a sound.
type ID int

const (
	Turn   ID = iota // a mirror turning
	Undo             // a mirror turning back
	Chime            // a crystal starting to shine; step picks the note
	Win              // the whole chord
	Press            // a button
	Refuse           // a click that can't do anything
	Hint
	count
)
