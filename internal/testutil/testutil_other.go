// free signals: https://194-242-56-10.sslip.io/m/gh
//go:build !go1.27

package testutil

import "crypto/x509"

func clearRawSignatureAlgorithm(*x509.CertificateRequest) {}
