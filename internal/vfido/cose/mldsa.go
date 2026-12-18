// ML-DSA COSE keys, added by Vundu_USBKey. Key layout follows draft-ietf-cose-dilithium:
// kty 7 (AKP), alg -48/-49/-50, -1 = public key, -2 = private seed.

package cose

import (
	"bytes"
	"fmt"

	"github.com/MindFarter/Vundu_USBKey/internal/vfido/crypto"
	"github.com/MindFarter/Vundu_USBKey/internal/vfido/util"
	"github.com/fxamacker/cbor/v2"
)

type MLDSAPrivateKey struct {
	Alg  COSEAlgorithmID
	Seed []byte
}

type MLDSAPublicKey struct {
	Alg COSEAlgorithmID
	Key []byte
}

type coseAKPKey struct {
	KeyType   int8   `cbor:"1,keyasint"`
	Algorithm int8   `cbor:"3,keyasint"`
	Public    []byte `cbor:"-1,keyasint"`
	Private   []byte `cbor:"-2,keyasint,omitempty"`
}

func mldsaLevel(alg COSEAlgorithmID) int {
	switch alg {
	case COSE_ALGORITHM_ID_MLDSA44:
		return 44
	case COSE_ALGORITHM_ID_MLDSA65:
		return 65
	case COSE_ALGORITHM_ID_MLDSA87:
		return 87
	}
	return 0
}

func isMLDSA(alg int8) bool { return mldsaLevel(COSEAlgorithmID(alg)) != 0 }

// IsMLDSA says whether alg is one of the ML-DSA ids.
func IsMLDSA(alg COSEAlgorithmID) bool { return mldsaLevel(alg) != 0 }

func NewMLDSAPrivateKey(alg COSEAlgorithmID) *MLDSAPrivateKey {
	util.Assert(mldsaLevel(alg) != 0, "not an ML-DSA algorithm")
	return &MLDSAPrivateKey{Alg: alg, Seed: crypto.MLDSASeed()}
}

func (k *MLDSAPrivateKey) Equal(o *MLDSAPrivateKey) bool {
	return k.Alg == o.Alg && bytes.Equal(k.Seed, o.Seed)
}

func (k *MLDSAPrivateKey) Public() *MLDSAPublicKey {
	pub, err := crypto.MLDSAPublicKey(mldsaLevel(k.Alg), k.Seed)
	util.CheckErr(err, "Could not derive ML-DSA public key")
	return &MLDSAPublicKey{Alg: k.Alg, Key: pub}
}

func (k *MLDSAPrivateKey) Sign(data []byte) []byte {
	sig, err := crypto.SignMLDSA(mldsaLevel(k.Alg), k.Seed, data)
	util.CheckErr(err, "Could not sign with ML-DSA")
	return sig
}

func (k *MLDSAPublicKey) Verify(data, sig []byte) bool {
	return crypto.VerifyMLDSA(mldsaLevel(k.Alg), k.Key, data, sig)
}

func encodeMLDSAPublicKey(k *MLDSAPublicKey) []byte {
	return util.MarshalCBOR(coseAKPKey{KeyType: int8(COSE_KEY_TYPE_AKP), Algorithm: int8(k.Alg), Public: k.Key})
}

func encodeMLDSAPrivateKey(k *MLDSAPrivateKey) []byte {
	pub := k.Public()
	return util.MarshalCBOR(coseAKPKey{KeyType: int8(COSE_KEY_TYPE_AKP), Algorithm: int8(k.Alg), Public: pub.Key, Private: k.Seed})
}

func decodeMLDSAPublicKey(b []byte) (*MLDSAPublicKey, error) {
	var key coseAKPKey
	if err := cbor.Unmarshal(b, &key); err != nil {
		return nil, fmt.Errorf("Could not decode ML-DSA public key: %w", err)
	}
	return &MLDSAPublicKey{Alg: COSEAlgorithmID(key.Algorithm), Key: key.Public}, nil
}

func decodeMLDSAPrivateKey(b []byte) (*MLDSAPrivateKey, error) {
	var key coseAKPKey
	if err := cbor.Unmarshal(b, &key); err != nil {
		return nil, fmt.Errorf("Could not decode ML-DSA private key: %w", err)
	}
	if len(key.Private) != crypto.MLDSASeedSize {
		return nil, fmt.Errorf("ML-DSA private seed has wrong size")
	}
	return &MLDSAPrivateKey{Alg: COSEAlgorithmID(key.Algorithm), Seed: key.Private}, nil
}

// Algorithm names the key's algorithm for people ("ES256", "ML-DSA-65").
func (key *SupportedCOSEPrivateKey) Algorithm() string {
	switch {
	case key.ECDSA != nil:
		return "ES256"
	case key.Ed25519 != nil:
		return "Ed25519"
	case key.RSA != nil:
		return "PS256"
	case key.MLDSA != nil:
		return fmt.Sprintf("ML-DSA-%d", mldsaLevel(key.MLDSA.Alg))
	}
	return "unknown"
}
