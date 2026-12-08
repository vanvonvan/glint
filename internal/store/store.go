// Package store keeps the player's progress and settings in one JSON file.
package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

// Result is the best result on one puzzle.
type Result struct {
	Stars int `json:"stars"`
	Moves int `json:"moves"`
}

type Settings struct {
	Volume       int  `json:"volume"` // 0 to 10
	Muted        bool `json:"muted"`
	ReduceMotion bool `json:"reduceMotion"`
	Fullscreen   bool `json:"fullscreen"`
	Width        int  `json:"width,omitempty"` // window size
	Height       int  `json:"height,omitempty"`
}

// Data is everything that is saved.
type Data struct {
	Version  int               `json:"version"`
	Journey  map[string]Result `json:"journey"` // by chapter and level, like "2-5"
	Daily    map[string]Result `json:"daily"`   // by date, like "2026-12-08"
	Endless  [3]int            `json:"endless"` // puzzles solved, by difficulty
	Settings Settings          `json:"settings"`
}

const version = 1

// Store is the saved data and where it lives.
type Store struct {
	Data
	path string
}

// Path returns where progress is kept. GLINT_DATA overrides the folder.
func Path() (string, error) {
	if dir := os.Getenv("GLINT_DATA"); dir != "" {
		return filepath.Join(dir, "progress.json"), nil
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "Glint", "progress.json"), nil
}

func fresh(path string) *Store {
	return &Store{path: path, Data: Data{
		Version: version, Journey: map[string]Result{}, Daily: map[string]Result{},
		Settings: Settings{Volume: 7},
	}}
}

// Open reads the saved data. It always returns a store that can be played
// with. When the file is damaged it is set aside, not deleted, and the error
// explains that to the player.
func Open(path string) (*Store, error) {
	s := fresh(path)
	raw, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		s.path = "" // don't overwrite what couldn't be read
		return s, fmt.Errorf("Your progress can't be read, so it won't be saved this time.")
	}
	if err := json.Unmarshal(raw, &s.Data); err != nil {
		s = fresh(path)
		if os.Rename(path, path+".damaged") != nil {
			s.path = ""
		}
		return s, fmt.Errorf("Your saved progress was damaged, so Glint is starting fresh.")
	}
	if s.Version > version {
		s.path = ""
		return s, fmt.Errorf("Your progress is from a newer Glint. It won't be changed.")
	}
	s.tidy()
	return s, nil
}

// tidy repairs values that a person editing the file might have broken.
func (s *Store) tidy() {
	s.Version = version
	if s.Journey == nil {
		s.Journey = map[string]Result{}
	}
	if s.Daily == nil {
		s.Daily = map[string]Result{}
	}
	s.Settings.Volume = min(10, max(0, s.Settings.Volume))
	for i := range s.Endless {
		s.Endless[i] = max(0, s.Endless[i])
	}
	for _, m := range []map[string]Result{s.Journey, s.Daily} {
		for k, r := range m {
			if r.Stars < 1 || r.Moves < 1 {
				delete(m, k)
			} else if r.Stars > 3 {
				r.Stars = 3
				m[k] = r
			}
		}
	}
}

// Save writes the data. It writes a new file and then swaps it in, so a crash
// can't leave half a file behind.
func (s *Store) Save() error {
	if s.path == "" {
		return nil
	}
	raw, err := json.MarshalIndent(s.Data, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return err
	}
	tmp := s.path + ".new"
	if err := os.WriteFile(tmp, append(raw, '\n'), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}

// Reset forgets all progress but keeps the settings.
func (s *Store) Reset() {
	keep := s.Settings
	s.Data = fresh("").Data
	s.Settings = keep
}

// better keeps the most stars and, separately, the fewest moves.
func better(old, r Result) Result {
	if old.Moves == 0 {
		return r
	}
	return Result{Stars: max(old.Stars, r.Stars), Moves: min(old.Moves, r.Moves)}
}

func journeyKey(chapter, level int) string { return fmt.Sprintf("%d-%d", chapter+1, level+1) }

// JourneyResult returns the best result on a level, zero if it isn't solved.
// Chapters and levels count from zero.
func (s *Store) JourneyResult(chapter, level int) Result {
	return s.Journey[journeyKey(chapter, level)]
}

func (s *Store) FinishJourney(chapter, level int, r Result) {
	k := journeyKey(chapter, level)
	s.Journey[k] = better(s.Journey[k], r)
}

// ChapterSolved counts the solved levels and the stars in a chapter.
func (s *Store) ChapterSolved(chapter, levels int) (solved, stars int) {
	for i := 0; i < levels; i++ {
		if r := s.JourneyResult(chapter, i); r.Stars > 0 {
			solved++
			stars += r.Stars
		}
	}
	return solved, stars
}

// NeedToUnlock is how many levels of a chapter open the next one.
const NeedToUnlock = 5

// Unlocked reports whether a chapter can be played. Levels played before stay
// open.
func (s *Store) Unlocked(chapter, levels int) bool {
	if chapter == 0 {
		return true
	}
	before, _ := s.ChapterSolved(chapter-1, levels)
	here, _ := s.ChapterSolved(chapter, levels)
	return before >= NeedToUnlock || here > 0
}

const dateFormat = "2006-01-02"

func (s *Store) DailyResult(date time.Time) Result { return s.Daily[date.Format(dateFormat)] }

func (s *Store) FinishDaily(date time.Time, r Result) {
	k := date.Format(dateFormat)
	s.Daily[k] = better(s.Daily[k], r)
}

// Streak counts the days in a row with a solved daily puzzle, up to today. A
// streak isn't lost until today is over.
func (s *Store) Streak(today time.Time) int {
	// Noon, so that changing the clocks can't skip or repeat a day.
	day := time.Date(today.Year(), today.Month(), today.Day(), 12, 0, 0, 0, time.UTC)
	if s.DailyResult(day).Stars == 0 {
		day = day.AddDate(0, 0, -1)
	}
	n := 0
	for s.DailyResult(day).Stars > 0 {
		n++
		day = day.AddDate(0, 0, -1)
	}
	return n
}
