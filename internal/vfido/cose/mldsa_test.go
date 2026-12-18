package cose

import "testing"

func TestMLDSAKeyRoundTrip(t *testing.T) {
	for _, alg := range []COSEAlgorithmID{COSE_ALGORITHM_ID_MLDSA44, COSE_ALGORITHM_ID_MLDSA65, COSE_ALGORITHM_ID_MLDSA87} {
		priv := &SupportedCOSEPrivateKey{MLDSA: NewMLDSAPrivateKey(alg)}
		back, err := UnmarshalCOSEPrivateKey(MarshalCOSEPrivateKey(priv))
		if err != nil || !back.Equal(priv) {
			t.Fatalf("alg %d: private key did not round trip: %v", alg, err)
		}
		pub, err := UnmarshalCOSEPublicKey(MarshalCOSEPublicKey(priv.Public()))
		if err != nil {
			t.Fatal(err)
		}
		sig := back.Sign([]byte("data"))
		if !pub.Verify([]byte("data"), sig) || pub.Verify([]byte("other"), sig) {
			t.Fatalf("alg %d: verify wrong", alg)
		}
	}
}
