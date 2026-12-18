package webauthn

import "github.com/MindFarter/Vundu_USBKey/internal/vfido/cose"

// ChooseAlgorithm picks the first algorithm in the site's own list that we support
// (ES256 or ML-DSA), because sites list their favourite first.
func ChooseAlgorithm(params []PublicKeyCredentialParams) (cose.COSEAlgorithmID, bool) {
	for _, p := range params {
		if p.Type != "public-key" {
			continue
		}
		if p.Algorithm == cose.COSE_ALGORITHM_ID_ES256 || cose.IsMLDSA(p.Algorithm) {
			return p.Algorithm, true
		}
	}
	return 0, false
}
