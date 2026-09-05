// Package protocol defines Rangoon's wire format and session crypto.
// This package is the contract between server and implants - a future
// Rust/Nim implant only needs to implement this format to interoperate.
package protocol

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
)

const (
	// KeySize is the AES-256 session key size.
	KeySize = 32
	// NonceSize is the AES-GCM nonce size.
	NonceSize = 12
)

// GenerateKeyPair creates a fresh X25519 keypair for session setup.
func GenerateKeyPair() (*ecdh.PrivateKey, error) {
	return ecdh.X25519().GenerateKey(rand.Reader)
}

// NewSessionKey derives the AES-256 session key:
//
//	HKDF-SHA256(salt = salt || implantPub || serverPub,
//	            ikm  = ecdhShared || PSK,
//	            info = "rangoon-session-v1")
//
// The PSK mixed into the IKM authenticates the handshake: an active
// MITM without the PSK cannot produce a key the peers will accept.
func NewSessionKey(shared []byte, psk string, salt, implantPub, serverPub []byte) ([]byte, error) {
	ikm := append(append([]byte{}, shared...), psk...)

	s := append(append([]byte{}, salt...), implantPub...)
	s = append(s, serverPub...)

	return hkdfSHA256(s, ikm, []byte("rangoon-session-v1"), KeySize)
}

// hkdfSHA256 implements HKDF extract-and-expand (RFC 5869).
func hkdfSHA256(salt, ikm, info []byte, length int) ([]byte, error) {
	ext := hmac.New(sha256.New, salt)
	ext.Write(ikm)
	prk := ext.Sum(nil)

	var okm, t []byte
	for i := byte(1); len(okm) < length; i++ {
		h := hmac.New(sha256.New, prk)
		h.Write(t)
		h.Write(info)
		h.Write([]byte{i})
		t = h.Sum(nil)
		okm = append(okm, t...)
	}
	return okm[:length], nil
}

// Seal encrypts with AES-256-GCM under a fresh random nonce.
// Returns (nonce, ciphertext||tag).
func Seal(key, plaintext []byte) (nonce, ct []byte, err error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, nil, err
	}
	nonce = make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, nil, err
	}
	return nonce, gcm.Seal(nil, nonce, plaintext, nil), nil
}

// Open decrypts AES-256-GCM.
func Open(key, nonce, ct []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	return gcm.Open(nil, nonce, ct, nil)
}
