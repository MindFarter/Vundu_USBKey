package crypto

import "testing"

func TestMLDSARoundTrip(t *testing.T) {
	for _, level := range []int{44, 65, 87} {
		seed := MLDSASeed()
		pub, err := MLDSAPublicKey(level, seed)
		if err != nil {
			t.Fatal(err)
		}
		msg := []byte("hello vundu")
		sig, err := SignMLDSA(level, seed, msg)
		if err != nil {
			t.Fatal(err)
		}
		if !VerifyMLDSA(level, pub, msg, sig) {
			t.Fatalf("level %d: good signature rejected", level)
		}
		if VerifyMLDSA(level, pub, []byte("other"), sig) {
			t.Fatalf("level %d: signature accepted for a different message", level)
		}
	}
	if _, err := SignMLDSA(44, []byte("short"), nil); err == nil {
		t.Fatal("short seed accepted")
	}
}
