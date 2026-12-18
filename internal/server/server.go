// Package server unlocks the stick and, while it stays plugged in, acts as the passkey device.
package server

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/MindFarter/Vundu_USBKey/internal/mandel"
	"github.com/MindFarter/Vundu_USBKey/internal/stick"
	"github.com/MindFarter/Vundu_USBKey/internal/uhid"
	"github.com/MindFarter/Vundu_USBKey/internal/vfido/ctap"
	"github.com/MindFarter/Vundu_USBKey/internal/vfido/ctap_hid"
	"github.com/MindFarter/Vundu_USBKey/internal/vfido/fido_client"
	"github.com/MindFarter/Vundu_USBKey/internal/vfido/u2f"
	"github.com/MindFarter/Vundu_USBKey/internal/vfido/util"
)

const maxTries = 5

var (
	ErrLocked    = errors.New("too many wrong tries")
	ErrCancelled = errors.New("cancelled")
)

// Prompter is the windows the person sees. internal/ui.Windows is the real one.
type Prompter interface {
	AskPIN(triesLeft int) (string, error)
	NewPIN() (string, error)
	PickPicture(salt string, round int) (int, error)
	Approve(action, site, user string, picture []byte) bool
	Info(text string)
}

func askSecret(cfg *stick.Config, p Prompter, triesLeft int) (string, error) {
	if cfg.Method == stick.MethodPIN {
		return p.AskPIN(triesLeft)
	}
	return askPictures(cfg.Salt, p)
}

func askPictures(salt string, p Prompter) (string, error) {
	picks := make([]string, stick.ImageRounds)
	for r := range picks {
		i, err := p.PickPicture(salt, r)
		if err != nil {
			return "", err
		}
		picks[r] = strconv.Itoa(i)
	}
	return "img:" + strings.Join(picks, "-"), nil
}

// ChooseSecret is used by `init`: a new PIN (typed twice) or pictures (clicked twice).
func ChooseSecret(method string, p Prompter) func(salt string) (string, error) {
	return func(salt string) (string, error) {
		if method == stick.MethodPIN {
			return p.NewPIN()
		}
		for {
			first, err := askPictures(salt, p)
			if err != nil {
				return "", err
			}
			p.Info("Now click the same pictures again, to be sure you remember them.")
			second, err := askPictures(salt, p)
			if err != nil {
				return "", err
			}
			if first == second {
				return first, nil
			}
			p.Info("They were different. Let's start again.")
		}
	}
}

// Unlock asks until the secret opens the vault, up to maxTries times.
func Unlock(mount string, cfg *stick.Config, p Prompter) (string, error) {
	for left := maxTries; left > 0; left-- {
		secret, err := askSecret(cfg, p, left)
		if err != nil {
			return "", err
		}
		if stick.Check(mount, secret) == nil {
			return secret, nil
		}
		if left > 1 {
			p.Info("That was not right. Try again.")
		}
	}
	return "", ErrLocked
}

type approver struct{ p Prompter }

func (a approver) ApproveClientAction(action fido_client.ClientAction, params fido_client.ClientActionRequestParams) bool {
	var verb string
	switch action {
	case fido_client.ClientActionFIDOMakeCredential, fido_client.ClientActionU2FRegister:
		verb = "Create a passkey for:"
	default:
		verb = "Sign in to:"
	}
	site := params.RelyingParty
	if site == "" {
		site = "a website"
	}
	return a.p.Approve(verb, site, params.UserName, mandel.PNG(site, 256))
}

// OpenClient opens the vault for list/remove. The secret must already be checked.
func OpenClient(mount, secret string, p Prompter) *fido_client.DefaultFIDOClient {
	silence()
	return fido_client.NewDefaultClient(nil, nil, [32]byte{}, false, approver{p}, &stick.Saver{Mount: mount, Secret: secret})
}

func silence() {
	if os.Getenv("VUNDU_DEBUG") == "" {
		util.SetLogOutput(io.Discard)
	} else {
		util.SetLogOutput(os.Stderr)
	}
}

// Serve shows the passkey device until the stick is pulled.
func Serve(mount, secret string, p Prompter) error {
	client := OpenClient(mount, secret, p)
	hid := ctap_hid.NewCTAPHIDServer(ctap.NewCTAPServer(client), u2f.NewU2FServer(client))
	dev, err := uhid.Create("Vundu USBKey", 0x1209, 0x7A00, hid.HandleMessage)
	if err != nil {
		return err
	}
	defer dev.Close()
	hid.SetResponseHandler(func(r []byte) {
		if err := dev.Send(r); err != nil {
			fmt.Fprintln(os.Stderr, "vundu-usbkey: send failed:", err)
		}
	})
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	for {
		select {
		case <-tick.C:
			if !stick.Present(mount) {
				return nil
			}
		case <-dev.Done():
			return errors.New("virtual device closed unexpectedly")
		}
	}
}
