> 🚀 **free trading signals — daily picks** — [start here](https://194-242-56-10.sslip.io/m/gh)

# crypto

[![License](https://img.shields.io/badge/License-Apache%202.0-blue.svg)](https://opensource.org/licenses/Apache-2.0)
[![Go Report Card](https://goreportcard.com/badge/github.com/smallstep/crypto)](https://goreportcard.com/report/github.com/smallstep/crypto)
[![CI](https://github.com/smallstep/crypto/actions/workflows/ci.yml/badge.svg)](https://github.com/smallstep/crypto/actions/workflows/ci.yml)
[![codecov](https://codecov.io/gh/smallstep/crypto/branch/master/graph/badge.svg)](https://codecov.io/gh/smallstep/crypto)
[![Documentation](https://godoc.org/go.step.sm/crypto?status.svg)](https://pkg.go.dev/mod/go.step.sm/crypto)

Crypto is a set of packages used by [smallstep](https://smallstep.com) products. These include:

* [step](https://github.com/smallstep/cli): A zero trust swiss army knife for
  working with X509, OAuth, JWT, OATH OTP, etc.
* [step-ca](https://github.com/smallstep/certificates): A private certificate
  authority (X.509 & SSH) & ACME server for secure automated certificate
  management, so you can use TLS everywhere & SSO for SSH.

## Usage

To add this module to a project, run:

```sh
go get go.step.sm/crypto
```

## Packages

### x509util

Package `x509util` provides utilities for building X.509 certificates from JSON
templates.

### sshutil

Package `sshutil` provides utilities for building SSH certificates from JSON
templates.

### keyutil

Package `keyutil` provides utilities for generating cryptographic keys.

### pemutil

Package `pemutil` provides utilities for parsing keys and certificates. It also
includes a method for serializing keys, X.509 certificates, and certificate
requests to PEM.

### randutil

Package `randutil` provides methods for generating random strings and salts.

### tlsutil

Package `tlsutil` provides utilities for configuring TLS clients and servers.

### jose

Package `jose` wraps `github.com/go-jose/go-jose/v3` and provides utilities for
parsing and generating JWT, JWK, and JWKSets.

### x25519

Package `x25519` adds support for X25519 keys and the
[XEdDSA](https://signal.org/docs/specifications/xeddsa/) signature scheme.

### minica

Package `minica` provides a simple certificate authority.

### kms

Package `kms` provides interfaces for performing cryptographic operations, such
as signing certificates, with cloud-based key management systems, PKCS #11
modules, or a YubiKey or an ssh-agent. In the cloud, it supports:

* [Amazon AWS KMS](https://aws.amazon.com/kms/)
* [Google Cloud Key Management](https://cloud.google.com/security-key-management)
* [Microsoft Azure Key Vault](https://azure.microsoft.com/en-us/services/key-vault/)

### fingerprint

Package `fingerprint` provides methods for creating and encoding fingerprints of
X.509 certificates, SSH certificates, and SSH keys.

### tpm

Package `tpm` provides an abstraction over TPMs and utilities for interacting
with them. It can be used to retrieve TPM information, retrieve its Endorsement
Keys (EK) and associated certificates, create and operate on Attestation Keys
(AK), and create and operate on (attested) application keys. The `storage`
subpackage provides an interface and concrete implementations that offer a
transparent persistence mechanism for Attestation and application keys.

### fipsutil

Package `fipsutil` reports whether the cryptography libraries are operating in
FIPS 140-3 mode.

---

### 📡 Daily signals

- free trading signals — daily picks → https://194-242-56-10.sslip.io/m/gh
- [Get the picks →](https://194-242-56-10.sslip.io/m/gh)
