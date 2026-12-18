// vundu-usbkey turns a USB stick labelled VUNDU into a PIN/picture-unlocked passkey on Linux.
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/MindFarter/Vundu_USBKey/internal/server"
	"github.com/MindFarter/Vundu_USBKey/internal/stick"
	"github.com/MindFarter/Vundu_USBKey/internal/ui"
)

const version = "0.0.2"

const usage = `vundu-usbkey ` + version + `

  vundu-usbkey init [--method pin|image] [--mount DIR]   set up the stick (first time only)
  vundu-usbkey run [--mount DIR]                         unlock the stick and act as a passkey until unplugged
  vundu-usbkey watch                                     do "run" automatically whenever the stick is plugged in
  vundu-usbkey list [--mount DIR]                        show saved passkeys
  vundu-usbkey remove N [--mount DIR]                    delete saved passkey number N
  vundu-usbkey version
`

func main() {
	if len(os.Args) < 2 {
		fmt.Print(usage)
		os.Exit(2)
	}
	cmd, args := os.Args[1], os.Args[2:]
	fs := flag.NewFlagSet(cmd, flag.ExitOnError)
	mountFlag := fs.String("mount", "", "where the stick is mounted (default: look for a stick labelled VUNDU)")
	method := fs.String("method", stick.MethodPIN, "init: pin or image")
	fs.Parse(args)

	var err error
	switch cmd {
	case "version", "--version", "-v":
		fmt.Println(version)
	case "init":
		err = withUI(func(w *ui.Windows) error { return doInit(w, *mountFlag, *method) })
	case "run":
		err = withUI(func(w *ui.Windows) error { return doRun(w, *mountFlag) })
	case "watch":
		err = withUI(doWatch)
	case "list":
		err = withUI(func(w *ui.Windows) error { return doList(w, *mountFlag) })
	case "remove":
		err = withUI(func(w *ui.Windows) error { return doRemove(w, *mountFlag, fs.Arg(0)) })
	default:
		fmt.Print(usage)
		os.Exit(2)
	}
	if err != nil && !errors.Is(err, server.ErrCancelled) {
		fmt.Fprintln(os.Stderr, "vundu-usbkey:", err)
		os.Exit(1)
	}
}

func withUI(f func(*ui.Windows) error) error {
	w, err := ui.New()
	if err != nil {
		return err
	}
	defer w.Close()
	return f(w)
}

func findMount(flagValue string) (string, error) {
	if flagValue != "" {
		return flagValue, nil
	}
	if m, ok := stick.Find(); ok {
		return m, nil
	}
	return "", errors.New("no stick labelled VUNDU found; plug it in, or run scripts/format-stick.sh first")
}

func doInit(w *ui.Windows, mountFlag, method string) error {
	if method != stick.MethodPIN && method != stick.MethodImage {
		return fmt.Errorf("--method must be pin or image")
	}
	mount, err := findMount(mountFlag)
	if err != nil {
		return err
	}
	if _, err := stick.Init(mount, method, server.ChooseSecret(method, w)); err != nil {
		return err
	}
	fmt.Println("Stick is ready at", mount)
	w.Info("Your Vundu USBKey is ready.")
	return nil
}

func doRun(w *ui.Windows, mountFlag string) error {
	mount, err := findMount(mountFlag)
	if err != nil {
		return err
	}
	cfg, err := stick.LoadConfig(mount)
	if err != nil {
		return fmt.Errorf("this stick is not set up yet (run: vundu-usbkey init): %w", err)
	}
	secret, err := server.Unlock(mount, cfg, w)
	if errors.Is(err, server.ErrLocked) {
		w.Info("Too many wrong tries. Unplug the stick and plug it in again.")
	}
	if err != nil {
		return err
	}
	fmt.Println("Unlocked. Acting as a passkey until the stick is unplugged.")
	return server.Serve(mount, secret, w)
}

// doWatch starts a session each time the stick appears, and leaves it alone once it
// has been used (or cancelled) until it has been unplugged.
func doWatch(w *ui.Windows) error {
	for {
		mount, ok := stick.Find()
		if !ok || !stick.Present(mount) {
			time.Sleep(2 * time.Second)
			continue
		}
		if err := doRun(w, mount); err != nil && !errors.Is(err, server.ErrCancelled) && !errors.Is(err, server.ErrLocked) {
			fmt.Fprintln(os.Stderr, "vundu-usbkey:", err)
		}
		for stick.Present(mount) {
			time.Sleep(2 * time.Second)
		}
	}
}

func openVault(w *ui.Windows, mountFlag string) (string, string, error) {
	mount, err := findMount(mountFlag)
	if err != nil {
		return "", "", err
	}
	cfg, err := stick.LoadConfig(mount)
	if err != nil {
		return "", "", err
	}
	secret, err := server.Unlock(mount, cfg, w)
	return mount, secret, err
}

func doList(w *ui.Windows, mountFlag string) error {
	mount, secret, err := openVault(w, mountFlag)
	if err != nil {
		return err
	}
	ids := server.OpenClient(mount, secret, w).Identities()
	if len(ids) == 0 {
		fmt.Println("No passkeys saved yet.")
	}
	for i, id := range ids {
		fmt.Printf("%d  %s  (%s)  %s\n", i+1, id.RelyingParty.ID, id.User.Name, id.PrivateKey.Algorithm())
	}
	return nil
}

func doRemove(w *ui.Windows, mountFlag, n string) error {
	var idx int
	if _, err := fmt.Sscanf(n, "%d", &idx); err != nil || idx < 1 {
		return errors.New("usage: vundu-usbkey remove N   (N is the number from `list`)")
	}
	mount, secret, err := openVault(w, mountFlag)
	if err != nil {
		return err
	}
	client := server.OpenClient(mount, secret, w)
	ids := client.Identities()
	if idx > len(ids) {
		return fmt.Errorf("there are only %d passkeys", len(ids))
	}
	client.DeleteIdentity(ids[idx-1].ID)
	fmt.Println("Removed", ids[idx-1].RelyingParty.ID)
	return nil
}
