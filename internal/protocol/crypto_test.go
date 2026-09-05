package protocol

import (
	"bytes"
	"crypto/rand"
	"testing"
)

func TestSessionKeyAgreementSealOpen(t *testing.T) {
	implantPriv, err := GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}
	serverPriv, err := GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}

	implantShared, err := implantPriv.ECDH(serverPriv.PublicKey())
	if err != nil {
		t.Fatal(err)
	}
	serverShared, err := serverPriv.ECDH(implantPriv.PublicKey())
	if err != nil {
		t.Fatal(err)
	}

	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		t.Fatal(err)
	}
	implantPub := implantPriv.PublicKey().Bytes()
	serverPub := serverPriv.PublicKey().Bytes()

	implantKey, err := NewSessionKey(implantShared, "test-psk", salt, implantPub, serverPub)
	if err != nil {
		t.Fatal(err)
	}
	serverKey, err := NewSessionKey(serverShared, "test-psk", salt, implantPub, serverPub)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(implantKey, serverKey) {
		t.Fatal("derived session keys differ")
	}

	nonce, ct, err := Seal(implantKey, []byte("hello"))
	if err != nil {
		t.Fatal(err)
	}
	pt, err := Open(serverKey, nonce, ct)
	if err != nil {
		t.Fatal(err)
	}
	if string(pt) != "hello" {
		t.Fatalf("got plaintext %q", pt)
	}
}

func TestOpenRejectsWrongPSK(t *testing.T) {
	implantPriv, err := GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}
	serverPriv, err := GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}
	shared, err := implantPriv.ECDH(serverPriv.PublicKey())
	if err != nil {
		t.Fatal(err)
	}

	salt := []byte("1234567890abcdef")
	implantPub := implantPriv.PublicKey().Bytes()
	serverPub := serverPriv.PublicKey().Bytes()

	goodKey, err := NewSessionKey(shared, "good-psk", salt, implantPub, serverPub)
	if err != nil {
		t.Fatal(err)
	}
	badKey, err := NewSessionKey(shared, "bad-psk", salt, implantPub, serverPub)
	if err != nil {
		t.Fatal(err)
	}

	nonce, ct, err := Seal(goodKey, []byte("secret"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Open(badKey, nonce, ct); err == nil {
		t.Fatal("Open succeeded with wrong PSK-derived key")
	}
}

func TestOpenRejectsTamperedCiphertext(t *testing.T) {
	key := bytes.Repeat([]byte{0x42}, KeySize)
	nonce, ct, err := Seal(key, []byte("secret"))
	if err != nil {
		t.Fatal(err)
	}
	ct[0] ^= 0xff

	if _, err := Open(key, nonce, ct); err == nil {
		t.Fatal("Open succeeded with tampered ciphertext")
	}
}
