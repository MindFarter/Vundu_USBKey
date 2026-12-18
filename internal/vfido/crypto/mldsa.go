// ML-DSA (FIPS 204) signing, added by Vundu_USBKey on top of Virtual FIDO.
// The maths comes from Cloudflare CIRCL (BSD-3-Clause).

package crypto

import (
	"fmt"

	"github.com/cloudflare/circl/sign/mldsa/mldsa44"
	"github.com/cloudflare/circl/sign/mldsa/mldsa65"
	"github.com/cloudflare/circl/sign/mldsa/mldsa87"
)

// MLDSASeedSize is the size of the seed we store instead of the full private key.
const MLDSASeedSize = 32

// MLDSASeed makes a fresh random seed.
func MLDSASeed() []byte { return RandomBytes(MLDSASeedSize) }

// MLDSAPublicKey returns the public key bytes for a seed. level is 44, 65 or 87.
func MLDSAPublicKey(level int, seed []byte) ([]byte, error) {
	if len(seed) != MLDSASeedSize {
		return nil, fmt.Errorf("ML-DSA seed must be %d bytes", MLDSASeedSize)
	}
	s := (*[MLDSASeedSize]byte)(seed)
	switch level {
	case 44:
		pk, _ := mldsa44.NewKeyFromSeed(s)
		return pk.MarshalBinary()
	case 65:
		pk, _ := mldsa65.NewKeyFromSeed(s)
		return pk.MarshalBinary()
	case 87:
		pk, _ := mldsa87.NewKeyFromSeed(s)
		return pk.MarshalBinary()
	}
	return nil, fmt.Errorf("unknown ML-DSA level %d", level)
}

// SignMLDSA signs data (pure ML-DSA, empty context, hedged) with the key made from seed.
func SignMLDSA(level int, seed []byte, data []byte) ([]byte, error) {
	if len(seed) != MLDSASeedSize {
		return nil, fmt.Errorf("ML-DSA seed must be %d bytes", MLDSASeedSize)
	}
	s := (*[MLDSASeedSize]byte)(seed)
	var err error
	var sig []byte
	switch level {
	case 44:
		_, sk := mldsa44.NewKeyFromSeed(s)
		sig = make([]byte, mldsa44.SignatureSize)
		err = mldsa44.SignTo(sk, data, nil, true, sig)
	case 65:
		_, sk := mldsa65.NewKeyFromSeed(s)
		sig = make([]byte, mldsa65.SignatureSize)
		err = mldsa65.SignTo(sk, data, nil, true, sig)
	case 87:
		_, sk := mldsa87.NewKeyFromSeed(s)
		sig = make([]byte, mldsa87.SignatureSize)
		err = mldsa87.SignTo(sk, data, nil, true, sig)
	default:
		return nil, fmt.Errorf("unknown ML-DSA level %d", level)
	}
	return sig, err
}

// VerifyMLDSA checks a signature made by SignMLDSA.
func VerifyMLDSA(level int, publicKey []byte, data []byte, sig []byte) bool {
	switch level {
	case 44:
		pk := new(mldsa44.PublicKey)
		return pk.UnmarshalBinary(publicKey) == nil && mldsa44.Verify(pk, data, nil, sig)
	case 65:
		pk := new(mldsa65.PublicKey)
		return pk.UnmarshalBinary(publicKey) == nil && mldsa65.Verify(pk, data, nil, sig)
	case 87:
		pk := new(mldsa87.PublicKey)
		return pk.UnmarshalBinary(publicKey) == nil && mldsa87.Verify(pk, data, nil, sig)
	}
	return false
}
