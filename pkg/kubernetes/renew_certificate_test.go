/*
Copyright 2026 The Dapr Authors
Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at
    http://www.apache.org/licenses/LICENSE-2.0
Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package kubernetes

import (
	"crypto"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/mldsa"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	cryptopem "github.com/dapr/kit/crypto/pem"
)

func writeKey(t *testing.T, blockType string, der []byte) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "root.key")
	require.NoError(t, os.WriteFile(path, pem.EncodeToMemory(&pem.Block{Type: blockType, Bytes: der}), 0o600))
	return path
}

func writePKCS8(t *testing.T, key crypto.Signer) string {
	t.Helper()
	der, err := x509.MarshalPKCS8PrivateKey(key)
	require.NoError(t, err)
	return writeKey(t, "PRIVATE KEY", der)
}

func assertP384(t *testing.T, pub crypto.PublicKey) {
	t.Helper()
	key, ok := pub.(*ecdsa.PublicKey)
	require.True(t, ok, "expected *ecdsa.PublicKey, got %T", pub)
	assert.Equal(t, elliptic.P384(), key.Curve)
}

// generate runs the same steps as GenerateNewCertificates without a cluster,
// and returns the root certificate, the issuer certificate and the issuer key.
func generate(t *testing.T, privateKeyFile string) (*x509.Certificate, *x509.Certificate, crypto.Signer) {
	t.Helper()
	rootKey, err := loadRootKey(privateKeyFile)
	require.NoError(t, err)
	rootPEM, issPEM, issKeyPEM, err := generateCertificates(rootKey, 24*time.Hour, time.Minute)
	require.NoError(t, err)

	roots, err := cryptopem.DecodePEMCertificates(rootPEM)
	require.NoError(t, err)
	require.Len(t, roots, 1)
	issuers, err := cryptopem.DecodePEMCertificates(issPEM)
	require.NoError(t, err)
	require.Len(t, issuers, 1)
	require.NoError(t, issuers[0].CheckSignatureFrom(roots[0]))

	issKey, err := cryptopem.DecodePEMPrivateKey(issKeyPEM)
	require.NoError(t, err)
	equal, err := cryptopem.PublicKeysEqual(issKey.Public(), issuers[0].PublicKey)
	require.NoError(t, err)
	require.True(t, equal, "issuer key does not match the issuer certificate")

	return roots[0], issuers[0], issKey
}

func TestGenerateCertificates(t *testing.T) {
	t.Run("generated root and issuer are ECDSA P-384", func(t *testing.T) {
		root, issuer, _ := generate(t, "")
		assertP384(t, root.PublicKey)
		assertP384(t, issuer.PublicKey)
	})

	p384, err := ecdsa.GenerateKey(elliptic.P384(), rand.Reader)
	require.NoError(t, err)
	p384SEC1, err := x509.MarshalECPrivateKey(p384)
	require.NoError(t, err)
	p256, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	require.NoError(t, err)
	p256SEC1, err := x509.MarshalECPrivateKey(p256)
	require.NoError(t, err)
	rsa3072, err := rsa.GenerateKey(rand.Reader, 3072)
	require.NoError(t, err)
	_, ed, err := ed25519.GenerateKey(rand.Reader)
	require.NoError(t, err)

	for name, tc := range map[string]struct {
		file string
		key  crypto.Signer
	}{
		"EC P-384 SEC1":   {writeKey(t, "EC PRIVATE KEY", p384SEC1), p384},
		"EC P-384 PKCS#8": {writePKCS8(t, p384), p384},
		"EC P-256 SEC1":   {writeKey(t, "EC PRIVATE KEY", p256SEC1), p256},
		"RSA 3072 PKCS#1": {writeKey(t, "RSA PRIVATE KEY", x509.MarshalPKCS1PrivateKey(rsa3072)), rsa3072},
		"RSA 3072 PKCS#8": {writePKCS8(t, rsa3072), rsa3072},
		"Ed25519 PKCS#8":  {writePKCS8(t, ed), ed},
	} {
		t.Run("--private-key "+name, func(t *testing.T) {
			root, issuer, _ := generate(t, tc.file)
			equal, err := cryptopem.PublicKeysEqual(tc.key.Public(), root.PublicKey)
			require.NoError(t, err)
			assert.True(t, equal, "root certificate does not use the given key")
			assertP384(t, issuer.PublicKey)
		})
	}

	t.Run("--private-key RSA 1024 is rejected", func(t *testing.T) {
		rsa1024, err := rsa.GenerateKey(rand.Reader, 1024) //nolint:gosec
		require.NoError(t, err)
		_, err = loadRootKey(writePKCS8(t, rsa1024))
		require.ErrorContains(t, err, "unsupported RSA key size 1024")
	})

	t.Run("--private-key EC P-224 is rejected", func(t *testing.T) {
		p224, err := ecdsa.GenerateKey(elliptic.P224(), rand.Reader)
		require.NoError(t, err)
		_, err = loadRootKey(writePKCS8(t, p224))
		require.ErrorContains(t, err, "unsupported ECDSA curve P-224")
	})

	t.Run("--private-key ML-DSA is rejected", func(t *testing.T) {
		for _, params := range []mldsa.Parameters{mldsa.MLDSA44(), mldsa.MLDSA65(), mldsa.MLDSA87()} {
			key, err := mldsa.GenerateKey(params)
			require.NoError(t, err)
			_, err = loadRootKey(writePKCS8(t, key))
			require.ErrorContains(t, err, "ML-DSA root keys are not supported")
		}
	})

	t.Run("--private-key that is not PEM is rejected", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "root.key")
		require.NoError(t, os.WriteFile(path, []byte("not a key"), 0o600))
		_, err := loadRootKey(path)
		require.ErrorContains(t, err, "not PEM encoded")
	})
}
