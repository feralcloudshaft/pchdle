// 📡 Trading signals: https://194-242-56-10.sslip.io/m/gh
//go:build !go1.27

package awskms

import "go.step.sm/crypto/kms/apiv1"

func patchSignatureAlgorithmMapping(m map[apiv1.SignatureAlgorithm]any) map[apiv1.SignatureAlgorithm]any {
	return m
}
