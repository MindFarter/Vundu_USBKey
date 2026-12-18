package ctap

import (
	"encoding/binary"
	"testing"

	"github.com/MindFarter/Vundu_USBKey/internal/vfido/cose"
	"github.com/MindFarter/Vundu_USBKey/internal/vfido/crypto"
	"github.com/MindFarter/Vundu_USBKey/internal/vfido/util"
	"github.com/MindFarter/Vundu_USBKey/internal/vfido/webauthn"
	"github.com/fxamacker/cbor/v2"
)

// Register with an ML-DSA-first site, then sign in and check the signature with the registered public key.
func TestMLDSARegisterAndSignIn(t *testing.T) {
	client := &dummyCTAPClient{}
	server := NewCTAPServer(client)
	cdh := crypto.HashSHA256([]byte("client data"))
	args := makeCredentialArgs{
		ClientDataHash: cdh,
		RP:             &webauthn.PublicKeyCredentialRPEntity{ID: "example.com", Name: "Example"},
		User:           &webauthn.PublicKeyCrendentialUserEntity{ID: []byte{1}, Name: "a", DisplayName: "A"},
		PubKeyCredParams: []webauthn.PublicKeyCredentialParams{
			{Type: "public-key", Algorithm: cose.COSE_ALGORITHM_ID_MLDSA65},
			{Type: "public-key", Algorithm: cose.COSE_ALGORITHM_ID_ES256},
		},
		Options: &makeCredentialOptions{ResidentKey: true},
	}
	resp := server.HandleMessage(append([]byte{byte(ctapCommandMakeCredential)}, util.MarshalCBOR(args)...))
	if resp[0] != byte(ctap1ErrSuccess) {
		t.Fatalf("make credential failed: %x", resp[0])
	}
	var made makeCredentialNoneResponse
	if err := cbor.Unmarshal(resp[1:], &made); err != nil {
		t.Fatal(err)
	}
	if made.FormatIdentifer != "none" {
		t.Fatalf("expected none attestation, got %q", made.FormatIdentifer)
	}
	// authData: rpIdHash(32) flags(1) counter(4) aaguid(16) credIdLen(2) credId pubkey
	ad := made.AuthData
	if ad[32]&0x04 == 0 {
		t.Fatal("user-verified flag not set")
	}
	idLen := int(binary.BigEndian.Uint16(ad[53:55]))
	credID := ad[55 : 55+idLen]
	pub, err := cose.UnmarshalCOSEPublicKey(ad[55+idLen:])
	if err != nil || pub.MLDSA == nil || pub.MLDSA.Alg != cose.COSE_ALGORITHM_ID_MLDSA65 {
		t.Fatalf("registered key is not ML-DSA-65: %v", err)
	}

	get := getAssertionArgs{
		RPID:           "example.com",
		ClientDataHash: cdh,
		AllowList:      []webauthn.PublicKeyCredentialDescriptor{{Type: "public-key", ID: credID}},
	}
	resp = server.HandleMessage(append([]byte{byte(ctapCommandGetAssertion)}, util.MarshalCBOR(get)...))
	if resp[0] != byte(ctap1ErrSuccess) {
		t.Fatalf("get assertion failed: %x", resp[0])
	}
	var got getAssertionResponse
	if err := cbor.Unmarshal(resp[1:], &got); err != nil {
		t.Fatal(err)
	}
	if !pub.Verify(util.Concat(got.AuthenticatorData, cdh), got.Signature) {
		t.Fatal("ML-DSA assertion signature does not verify")
	}
}

func TestUnsupportedAlgorithmRefused(t *testing.T) {
	server := NewCTAPServer(&dummyCTAPClient{})
	args := makeCredentialArgs{
		ClientDataHash:   []byte{1},
		RP:               &webauthn.PublicKeyCredentialRPEntity{ID: "x", Name: "x"},
		User:             &webauthn.PublicKeyCrendentialUserEntity{ID: []byte{1}},
		PubKeyCredParams: []webauthn.PublicKeyCredentialParams{{Type: "public-key", Algorithm: -257}},
	}
	resp := server.HandleMessage(append([]byte{byte(ctapCommandMakeCredential)}, util.MarshalCBOR(args)...))
	if resp[0] != byte(ctap2ErrUnsupportedAlgorithm) {
		t.Fatalf("expected unsupported algorithm, got %x", resp[0])
	}
}
