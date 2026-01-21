package security

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/pem"
	"os"
)

// Signer handles pack signing
type Signer struct {
	privateKey *rsa.PrivateKey
}

// Verifier handles pack verification
type Verifier struct {
	publicKey *rsa.PublicKey
}

// NewSigner creates a new signer with a private key
func NewSigner(keyPath string) (*Signer, error) {
	data, err := os.ReadFile(keyPath)
	if err != nil {
		return nil, err
	}

	block, _ := pem.Decode(data)
	if block == nil {
		return nil, &SignatureError{"failed to parse PEM block"}
	}

	key, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err != nil {
		return nil, err
	}

	return &Signer{privateKey: key}, nil
}

// Sign signs data and returns the signature
func (s *Signer) Sign(data []byte) ([]byte, error) {
	hash := sha256.Sum256(data)
	return rsa.SignPKCS1v15(rand.Reader, s.privateKey, crypto.SHA256, hash[:])
}

// NewVerifier creates a new verifier with a public key
func NewVerifier(keyPath string) (*Verifier, error) {
	data, err := os.ReadFile(keyPath)
	if err != nil {
		return nil, err
	}

	block, _ := pem.Decode(data)
	if block == nil {
		return nil, &SignatureError{"failed to parse PEM block"}
	}

	pub, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, err
	}

	rsaPub, ok := pub.(*rsa.PublicKey)
	if !ok {
		return nil, &SignatureError{"not an RSA public key"}
	}

	return &Verifier{publicKey: rsaPub}, nil
}

// Verify verifies a signature
func (v *Verifier) Verify(data, signature []byte) error {
	hash := sha256.Sum256(data)
	return rsa.VerifyPKCS1v15(v.publicKey, crypto.SHA256, hash[:], signature)
}

// SignatureError represents a signature operation error
type SignatureError struct {
	Message string
}

func (e *SignatureError) Error() string {
	return "signature error: " + e.Message
}
