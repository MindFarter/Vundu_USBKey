package stick

import (
	"errors"
	"os"
	"testing"
)

func TestInitCheckAndNoOverwrite(t *testing.T) {
	m := t.TempDir()
	cfg, err := Init(m, MethodPIN, fixed("1234"))
	if err != nil || cfg.Method != MethodPIN || cfg.Salt == "" {
		t.Fatalf("init: %v %+v", err, cfg)
	}
	if err := Check(m, "1234"); err != nil {
		t.Fatalf("right PIN refused: %v", err)
	}
	if err := Check(m, "1235"); err == nil {
		t.Fatal("wrong PIN accepted")
	}
	before, _ := os.ReadFile(VaultPath(m))
	if _, err := Init(m, MethodPIN, fixed("9999")); !errors.Is(err, ErrExists) {
		t.Fatalf("second init must refuse, got %v", err)
	}
	after, _ := os.ReadFile(VaultPath(m))
	if string(before) != string(after) {
		t.Fatal("existing vault was changed")
	}
	got, err := LoadConfig(m)
	if err != nil || got.Salt != cfg.Salt {
		t.Fatalf("config round trip: %v", err)
	}
}

func TestPresent(t *testing.T) {
	m := t.TempDir()
	if Present(m) {
		t.Fatal("empty dir is not a stick")
	}
	Init(m, MethodImage, fixed("img:1-2-3"))
	if !Present(m) {
		t.Fatal("initialised stick not seen")
	}
	os.RemoveAll(m + "/vundu")
	if Present(m) {
		t.Fatal("removed stick still seen")
	}
}

func fixed(s string) func(string) (string, error) {
	return func(string) (string, error) { return s, nil }
}
