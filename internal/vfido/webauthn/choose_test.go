package webauthn

import (
	"testing"

	"github.com/MindFarter/Vundu_USBKey/internal/vfido/cose"
)

func TestChooseAlgorithm(t *testing.T) {
	p := func(a cose.COSEAlgorithmID) PublicKeyCredentialParams {
		return PublicKeyCredentialParams{Type: "public-key", Algorithm: a}
	}
	if a, ok := ChooseAlgorithm([]PublicKeyCredentialParams{p(-257), p(-7)}); !ok || a != cose.COSE_ALGORITHM_ID_ES256 {
		t.Fatal("expected ES256")
	}
	if a, ok := ChooseAlgorithm([]PublicKeyCredentialParams{p(-48), p(-7)}); !ok || a != cose.COSE_ALGORITHM_ID_MLDSA44 {
		t.Fatal("site's first supported choice (ML-DSA-44) should win")
	}
	if _, ok := ChooseAlgorithm([]PublicKeyCredentialParams{p(-257)}); ok {
		t.Fatal("RS256 only must be unsupported")
	}
}
