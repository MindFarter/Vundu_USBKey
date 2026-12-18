// Package ui shows the PIN pad, picture grids and sign-in windows (Tk, through python3).
package ui

import (
	_ "embed"
	"errors"
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/MindFarter/Vundu_USBKey/internal/mandel"
	"github.com/MindFarter/Vundu_USBKey/internal/server"
	"github.com/MindFarter/Vundu_USBKey/internal/stick"
)

//go:embed ui.py
var script []byte

// ErrCancelled means the person closed the window.
var ErrCancelled = server.ErrCancelled

type Windows struct{ dir, script string }

// New checks python3 + Tk are installed and unpacks the window script.
func New() (*Windows, error) {
	if out, err := exec.Command("python3", "-c", "import tkinter").CombinedOutput(); err != nil {
		return nil, fmt.Errorf("python3 with Tk is needed (sudo apt install python3-tk): %s", strings.TrimSpace(string(out)))
	}
	dir, err := os.MkdirTemp("", "vundu-ui-")
	if err != nil {
		return nil, err
	}
	w := &Windows{dir: dir, script: filepath.Join(dir, "ui.py")}
	if err := os.WriteFile(w.script, script, 0o600); err != nil {
		os.RemoveAll(dir)
		return nil, err
	}
	return w, nil
}

func (w *Windows) Close() { os.RemoveAll(w.dir) }

func (w *Windows) run(args ...string) (string, error) {
	out, err := exec.Command("python3", append([]string{w.script}, args...)...).Output()
	if err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) && ee.ExitCode() == 1 {
			return "", ErrCancelled
		}
		return "", fmt.Errorf("window failed: %w", err)
	}
	return strings.TrimSpace(string(out)), nil
}

func (w *Windows) AskPIN(triesLeft int) (string, error) {
	return w.run("pin", "--tries", strconv.Itoa(triesLeft))
}

func (w *Windows) NewPIN() (string, error) {
	return w.run("pin", "--confirm", "--title", "New Vundu USBKey PIN")
}

// PickPicture shows this round's grid (same pictures every time, new order) and returns the index clicked.
func (w *Windows) PickPicture(salt string, round int) (int, error) {
	order := rand.Perm(stick.ImagePool)
	args := []string{"pick", "--text", fmt.Sprintf("Click your picture (%d of %d)", round+1, stick.ImageRounds)}
	for _, i := range order {
		f := filepath.Join(w.dir, fmt.Sprintf("p-%s-%d-%d.png", salt, round, i))
		if _, err := os.Stat(f); err != nil {
			if err := os.WriteFile(f, mandel.PNG(PictureName(salt, round, i), 130), 0o600); err != nil {
				return 0, err
			}
		}
		args = append(args, fmt.Sprintf("%s=%d", f, i))
	}
	out, err := w.run(args...)
	if err != nil {
		return 0, err
	}
	return strconv.Atoi(out)
}

// PictureName is what a grid picture is drawn from, so it is unique to this stick.
func PictureName(salt string, round, i int) string {
	return fmt.Sprintf("vundu/%s/%d/%d", salt, round, i)
}

// Approve asks Yes/No for a sign-in, with the site's own Mandelbrot picture. No answer in 60s is No.
func (w *Windows) Approve(action, site, user string, picture []byte) bool {
	f := filepath.Join(w.dir, "approve.png")
	if err := os.WriteFile(f, picture, 0o600); err != nil {
		return false
	}
	_, err := w.run("approve", "--action", action, "--site", site, "--user", user, "--image", f, "--timeout", "60")
	return err == nil
}

func (w *Windows) Info(text string) { w.run("info", text) }
