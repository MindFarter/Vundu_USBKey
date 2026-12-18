package server

import (
	"errors"
	"testing"

	"github.com/MindFarter/Vundu_USBKey/internal/stick"
)

type fake struct {
	pins  []string
	picks []int
	asked int
	infos int
}

func (f *fake) AskPIN(int) (string, error) {
	if f.asked >= len(f.pins) {
		return "", ErrCancelled
	}
	f.asked++
	return f.pins[f.asked-1], nil
}
func (f *fake) NewPIN() (string, error) { return "4321", nil }
func (f *fake) PickPicture(salt string, round int) (int, error) {
	if f.asked >= len(f.picks) {
		return 0, ErrCancelled
	}
	f.asked++
	return f.picks[f.asked-1], nil
}
func (f *fake) Approve(a, s, u string, p []byte) bool { return false }
func (f *fake) Info(string)                           { f.infos++ }

func fixed(s string) func(string) (string, error) {
	return func(string) (string, error) { return s, nil }
}

func TestUnlockRetriesThenLocks(t *testing.T) {
	m := t.TempDir()
	cfg, _ := stick.Init(m, stick.MethodPIN, fixed("1234"))
	f := &fake{pins: []string{"1111", "2222", "3333", "4444", "5555", "1234"}}
	if _, err := Unlock(m, cfg, f); !errors.Is(err, ErrLocked) {
		t.Fatalf("want locked after %d wrong tries, got %v", maxTries, err)
	}
	if f.asked != maxTries {
		t.Fatalf("asked %d times", f.asked)
	}
}

func TestUnlockAcceptsRightPINAfterWrongOne(t *testing.T) {
	m := t.TempDir()
	cfg, _ := stick.Init(m, stick.MethodPIN, fixed("1234"))
	got, err := Unlock(m, cfg, &fake{pins: []string{"0000", "1234"}})
	if err != nil || got != "1234" {
		t.Fatalf("got %q %v", got, err)
	}
}

func TestUnlockCancelled(t *testing.T) {
	m := t.TempDir()
	cfg, _ := stick.Init(m, stick.MethodPIN, fixed("1234"))
	if _, err := Unlock(m, cfg, &fake{}); !errors.Is(err, ErrCancelled) {
		t.Fatalf("got %v", err)
	}
}

func TestPictureUnlock(t *testing.T) {
	m := t.TempDir()
	f := &fake{picks: []int{3, 7, 1}}
	cfg, err := stick.Init(m, stick.MethodImage, ChooseSecret(stick.MethodImage, &fake{picks: []int{3, 7, 1, 3, 7, 1}}))
	if err != nil {
		t.Fatal(err)
	}
	if got, err := Unlock(m, cfg, f); err != nil || got != "img:3-7-1" {
		t.Fatalf("got %q %v", got, err)
	}
	wrong := &fake{picks: []int{3, 7, 2, 3, 7, 1}}
	if got, err := Unlock(m, cfg, wrong); err != nil || got != "img:3-7-1" {
		t.Fatalf("second try should win: %q %v", got, err)
	}
}
