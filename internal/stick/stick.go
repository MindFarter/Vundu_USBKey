// Package stick finds the VUNDU stick and keeps its config and encrypted vault.
package stick

import (
	"bufio"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/MindFarter/Vundu_USBKey/internal/vfido/cose"
	"github.com/MindFarter/Vundu_USBKey/internal/vfido/crypto"
	"github.com/MindFarter/Vundu_USBKey/internal/vfido/identities"
)

const (
	Label       = "VUNDU"
	MethodPIN   = "pin"
	MethodImage = "image"
	// ImageRounds is how many picture grids you click through; ImagePool is pictures per grid.
	ImageRounds = 3
	ImagePool   = 9
)

var ErrExists = errors.New("this stick already has a Vundu vault")

type Config struct {
	Version int    `json:"version"`
	Method  string `json:"method"`
	Salt    string `json:"salt"` // makes the picture grids unique to this stick
}

func dir(mount string) string        { return filepath.Join(mount, "vundu") }
func ConfigPath(mount string) string { return filepath.Join(dir(mount), "config.json") }
func VaultPath(mount string) string  { return filepath.Join(dir(mount), "vault.bin") }

// Find returns where the stick is mounted. VUNDU_STICK overrides (for testing).
func Find() (string, bool) {
	if m := os.Getenv("VUNDU_STICK"); m != "" {
		return m, true
	}
	f, err := os.Open("/proc/mounts")
	if err != nil {
		return "", false
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		fields := strings.Fields(sc.Text())
		if len(fields) < 3 {
			continue
		}
		mp := strings.ReplaceAll(fields[1], `\040`, " ")
		if strings.EqualFold(filepath.Base(mp), Label) {
			return mp, true
		}
	}
	return "", false
}

// Present says whether the stick (and its config) can still be read.
func Present(mount string) bool {
	_, err := os.Stat(ConfigPath(mount))
	return err == nil
}

func LoadConfig(mount string) (*Config, error) {
	b, err := os.ReadFile(ConfigPath(mount))
	if err != nil {
		return nil, err
	}
	var c Config
	if err := json.Unmarshal(b, &c); err != nil {
		return nil, fmt.Errorf("config.json is damaged: %w", err)
	}
	if c.Method != MethodPIN && c.Method != MethodImage {
		return nil, fmt.Errorf("config.json has unknown method %q", c.Method)
	}
	return &c, nil
}

// Init sets up a new vault. choose is asked for the secret (PIN or pictures) once the stick's
// salt exists, because the picture grids depend on it. It never overwrites an existing vault.
func Init(mount, method string, choose func(salt string) (string, error)) (*Config, error) {
	if _, err := os.Stat(VaultPath(mount)); err == nil {
		return nil, ErrExists
	}
	if err := os.MkdirAll(dir(mount), 0o755); err != nil {
		return nil, err
	}
	salt := make([]byte, 8)
	if _, err := rand.Read(salt); err != nil {
		return nil, err
	}
	cfg := &Config{Version: 1, Method: method, Salt: hex.EncodeToString(salt)}
	secret, err := choose(cfg.Salt)
	if err != nil {
		return nil, err
	}

	caKey, err := identities.CreateCAPrivateKey()
	if err != nil {
		return nil, err
	}
	ca, err := identities.CreateSelfSignedCA(caKey)
	if err != nil {
		return nil, err
	}
	state := identities.FIDODeviceConfig{
		EncryptionKey:          crypto.GenerateSymmetricKey(),
		AttestationCertificate: ca.Raw,
		AttestationPrivateKey:  cose.MarshalCOSEPrivateKey(caKey),
		AuthenticationCounter:  1,
		Sources:                []identities.SavedCredentialSource{},
	}
	blob, err := identities.EncryptFIDOState(state, secret)
	if err != nil {
		return nil, err
	}
	if err := WriteFileSafely(VaultPath(mount), blob); err != nil {
		return nil, err
	}
	cb, _ := json.MarshalIndent(cfg, "", "  ")
	if err := WriteFileSafely(ConfigPath(mount), cb); err != nil {
		return nil, err
	}
	return cfg, nil
}

// Check says whether secret opens the vault.
func Check(mount, secret string) error {
	b, err := os.ReadFile(VaultPath(mount))
	if err != nil {
		return err
	}
	if _, err := identities.DecryptFIDOState(b, secret); err != nil {
		return errors.New("wrong PIN or picture")
	}
	return nil
}

// WriteFileSafely writes to a temp file, flushes it, then renames, so a pulled stick
// never leaves a half-written vault.
func WriteFileSafely(path string, data []byte) error {
	tmp := path + ".tmp"
	f, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	if _, err := f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// Saver lets the passkey code store its vault on the stick.
type Saver struct {
	Mount  string
	Secret string
}

func (s *Saver) SaveData(data []byte) {
	if err := WriteFileSafely(VaultPath(s.Mount), data); err != nil {
		fmt.Fprintln(os.Stderr, "vundu-usbkey: could not save vault:", err)
	}
}

func (s *Saver) RetrieveData() []byte {
	b, err := os.ReadFile(VaultPath(s.Mount))
	if err != nil {
		return nil
	}
	return b
}

func (s *Saver) Passphrase() string { return s.Secret }
