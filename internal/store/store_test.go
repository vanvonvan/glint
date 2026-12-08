package store

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func open(t *testing.T, path string) *Store {
	t.Helper()
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func day(d int) time.Time { return time.Date(2026, 3, d, 9, 0, 0, 0, time.Local) }

func TestFirstStart(t *testing.T) {
	s := open(t, filepath.Join(t.TempDir(), "new", "progress.json"))
	if s.Settings.Volume != 7 || s.Settings.Muted || len(s.Journey) != 0 {
		t.Errorf("defaults: %+v", s.Data)
	}
	if !s.Unlocked(0, 8) || s.Unlocked(1, 8) {
		t.Error("only the first chapter should be open")
	}
	if err := s.Save(); err != nil {
		t.Errorf("saving into a new folder: %v", err)
	}
}

func TestSaveAndOpen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "progress.json")
	s := open(t, path)
	s.FinishJourney(1, 4, Result{2, 9})
	s.FinishDaily(day(3), Result{3, 5})
	s.Endless = [3]int{4, 0, 1}
	s.Settings = Settings{Volume: 3, Muted: true, ReduceMotion: true, Fullscreen: true, Width: 900, Height: 700}
	if err := s.Save(); err != nil {
		t.Fatal(err)
	}
	if got := open(t, path); !reflect.DeepEqual(got.Data, s.Data) {
		t.Errorf("got %+v\nwant %+v", got.Data, s.Data)
	}
	if files, _ := os.ReadDir(filepath.Dir(path)); len(files) != 1 {
		t.Errorf("left extra files behind: %v", files)
	}
}

func TestKeepsTheBest(t *testing.T) {
	s := open(t, filepath.Join(t.TempDir(), "p"))
	for _, r := range []Result{{2, 7}, {3, 5}, {1, 12}} {
		s.FinishJourney(0, 0, r)
		s.FinishDaily(day(1), r)
	}
	if got := s.JourneyResult(0, 0); got != (Result{3, 5}) {
		t.Errorf("journey best = %+v", got)
	}
	if got := s.DailyResult(day(1)); got != (Result{3, 5}) {
		t.Errorf("daily best = %+v", got)
	}
	if got := s.JourneyResult(0, 1); got != (Result{}) {
		t.Errorf("unplayed level = %+v", got)
	}
}

func TestUnlocking(t *testing.T) {
	s := open(t, filepath.Join(t.TempDir(), "p"))
	for i := 0; i < NeedToUnlock; i++ {
		if s.Unlocked(1, 8) {
			t.Fatalf("chapter 2 opened after %d levels", i)
		}
		s.FinishJourney(0, 7-i, Result{1, 9}) // in any order
	}
	if !s.Unlocked(1, 8) || s.Unlocked(2, 8) {
		t.Error("chapter 2 should be open, and 3 shut")
	}
	if solved, stars := s.ChapterSolved(0, 8); solved != 5 || stars != 5 {
		t.Errorf("chapter 1: %d solved, %d stars", solved, stars)
	}
	s.FinishJourney(3, 0, Result{1, 9})
	if !s.Unlocked(3, 8) {
		t.Error("a chapter that was played closed again")
	}
}

func TestStreak(t *testing.T) {
	s := open(t, filepath.Join(t.TempDir(), "p"))
	if s.Streak(day(10)) != 0 {
		t.Error("streak without playing")
	}
	for _, d := range []int{6, 8, 9} {
		s.FinishDaily(day(d), Result{1, 9})
	}
	for d, want := range map[int]int{6: 1, 7: 1, 8: 1, 9: 2, 10: 2, 11: 0} {
		if got := s.Streak(day(d)); got != want {
			t.Errorf("streak on day %d = %d, want %d", d, got, want)
		}
	}
}

func TestStreakAcrossMonthsAndClockChanges(t *testing.T) {
	s := open(t, filepath.Join(t.TempDir(), "p"))
	zone, err := time.LoadLocation("Europe/Bucharest")
	if err != nil {
		t.Skip(err)
	}
	for d := 20; d < 45; d++ { // 20 March to 13 April, with a clock change
		s.FinishDaily(time.Date(2026, 3, d, 0, 30, 0, 0, zone), Result{1, 9})
	}
	if got := s.Streak(time.Date(2026, 4, 13, 23, 30, 0, 0, zone)); got != 25 {
		t.Errorf("streak = %d, want 25", got)
	}
}

func TestDamagedFileIsSetAside(t *testing.T) {
	path := filepath.Join(t.TempDir(), "progress.json")
	if err := os.WriteFile(path, []byte(`{"journey": {"1-1"`), 0o644); err != nil {
		t.Fatal(err)
	}
	s, err := Open(path)
	if err == nil || !strings.Contains(err.Error(), "damaged") {
		t.Errorf("error = %v", err)
	}
	if s.Settings.Volume != 7 || s.Journey == nil {
		t.Error("the fresh start isn't usable")
	}
	if raw, _ := os.ReadFile(path + ".damaged"); !strings.Contains(string(raw), "1-1") {
		t.Error("the damaged file wasn't kept")
	}
	if err := s.Save(); err != nil {
		t.Error(err)
	}
	open(t, path)
}

func TestUnreadableAndNewerFilesAreLeftAlone(t *testing.T) {
	dir := t.TempDir() // a folder in place of the file can't be read
	s, err := Open(dir)
	if err == nil || s == nil || s.Save() != nil {
		t.Errorf("unreadable: %v", err)
	}
	path := filepath.Join(dir, "progress.json")
	newer := `{"version": 99, "journey": {}, "future": true}`
	if err := os.WriteFile(path, []byte(newer), 0o644); err != nil {
		t.Fatal(err)
	}
	s, err = Open(path)
	if err == nil || !strings.Contains(err.Error(), "newer") {
		t.Errorf("error = %v", err)
	}
	s.FinishJourney(0, 0, Result{3, 1})
	if err := s.Save(); err != nil {
		t.Error(err)
	}
	if raw, _ := os.ReadFile(path); string(raw) != newer {
		t.Error("overwrote progress from a newer version")
	}
}

func TestTidiesOddValues(t *testing.T) {
	path := filepath.Join(t.TempDir(), "progress.json")
	odd := `{"version":1,"journey":{"1-1":{"stars":9,"moves":2},"1-2":{"stars":0,"moves":0}},"daily":null,"endless":[-4,2,0],"settings":{"volume":400}}`
	if err := os.WriteFile(path, []byte(odd), 0o644); err != nil {
		t.Fatal(err)
	}
	s := open(t, path)
	if s.Settings.Volume != 10 || s.Endless != [3]int{0, 2, 0} || s.JourneyResult(0, 0).Stars != 3 || len(s.Journey) != 1 {
		t.Errorf("%+v", s.Data)
	}
	s.FinishDaily(day(1), Result{1, 1}) // must not panic
}

func TestSaveReportsFailure(t *testing.T) {
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	s := fresh(filepath.Join(file, "progress.json")) // a file where a folder should be
	if s.Save() == nil {
		t.Error("claims to have saved")
	}
}

func TestPath(t *testing.T) {
	t.Setenv("GLINT_DATA", "/somewhere")
	if p, err := Path(); err != nil || p != filepath.Join("/somewhere", "progress.json") {
		t.Errorf("%s, %v", p, err)
	}
	t.Setenv("GLINT_DATA", "")
	t.Setenv("HOME", "/home/me")
	t.Setenv("XDG_CONFIG_HOME", "")
	if p, err := Path(); err != nil || !strings.HasPrefix(p, "/home/me") || !strings.Contains(p, "Glint") {
		t.Errorf("%s, %v", p, err)
	}
}

func TestReset(t *testing.T) {
	path := filepath.Join(t.TempDir(), "progress.json")
	s := open(t, path)
	s.FinishJourney(0, 0, Result{3, 1})
	s.FinishDaily(day(1), Result{3, 1})
	s.Endless[1], s.Settings.Volume = 5, 2
	s.Reset()
	if err := s.Save(); err != nil {
		t.Fatal(err)
	}
	s = open(t, path)
	if len(s.Journey) != 0 || len(s.Daily) != 0 || s.Endless != [3]int{} || s.Settings.Volume != 2 {
		t.Errorf("after a reset: %+v", s.Data)
	}
}
