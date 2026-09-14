package mythiccrypto

import (
	"bytes"
	"encoding/base64"
	"encoding/hex"
	"strings"
	"testing"
)

// Cross-implementation vector: AES-256-CBC ciphertext produced by
// OpenSSL 3.6 (enc -aes-256-cbc -nosalt) and HMAC-SHA256 by Python
// hashlib — neither shares code with Go's crypto, so agreement proves
// the format, not just self-consistency.
const (
	vecKeyHex = "000102030405060708090a0b0c0d0e0f101112131415161718191a1b1c1d1e1f"
	vecIVHex  = "0f0e0d0c0b0a09080706050403020100"
	vecCTHex  = "d79eb9c50d112515606fee59575767d7f0a0858ab0f252af6548d947802303dea6e0e0c322cc06f22ec52bb36e87a061d51bdd1e9c831365a800e3f5188f85de72e252a67798e8692dbe460452eac1ad"
	vecHMAC   = "04bc36967960a7493fefcb2d2ad914c0df181b8fbd8fd884ac1121124a0250d6"
	vecPT     = `{"action":"checkin","uuid":"11111111-2222-3333-4444-555555555555"}`
)

func vecKey(t *testing.T) []byte {
	t.Helper()
	key, err := hex.DecodeString(vecKeyHex)
	if err != nil || len(key) != KeySize {
		t.Fatalf("bad vector key: %v", err)
	}
	return key
}

// TestSealMatchesOpenSSL proves our CBC+PKCS7+HMAC layout byte-for-byte
// against the externally generated vector.
func TestSealMatchesOpenSSL(t *testing.T) {
	key := vecKey(t)
	iv, _ := hex.DecodeString(vecIVHex)
	wantCT, _ := hex.DecodeString(vecCTHex)
	wantMAC, _ := hex.DecodeString(vecHMAC)

	raw, err := seal(key, iv, []byte(vecPT))
	if err != nil {
		t.Fatal(err)
	}
	if len(raw) != IVSize+len(wantCT)+HMACSize {
		t.Fatalf("sealed length %d, want %d", len(raw), IVSize+len(wantCT)+HMACSize)
	}
	if !bytes.Equal(raw[:IVSize], iv) {
		t.Fatal("IV prefix mismatch")
	}
	if !bytes.Equal(raw[IVSize:IVSize+len(wantCT)], wantCT) {
		t.Fatal("ciphertext mismatch vs OpenSSL output")
	}
	if !bytes.Equal(raw[IVSize+len(wantCT):], wantMAC) {
		t.Fatal("HMAC mismatch vs Python hashlib output")
	}
}

// TestDecryptExternalVector decrypts a blob assembled entirely outside Go.
func TestDecryptExternalVector(t *testing.T) {
	key := vecKey(t)
	iv, _ := hex.DecodeString(vecIVHex)
	ct, _ := hex.DecodeString(vecCTHex)
	mac, _ := hex.DecodeString(vecHMAC)
	raw := append(append(append([]byte{}, iv...), ct...), mac...)
	wire := base64.StdEncoding.EncodeToString(raw)

	pt, err := Decrypt(key, wire)
	if err != nil {
		t.Fatal(err)
	}
	if string(pt) != vecPT {
		t.Fatalf("plaintext mismatch: %q", pt)
	}
}

func TestRoundTripSizes(t *testing.T) {
	key := vecKey(t)
	for _, n := range []int{0, 1, 15, 16, 17, 32, 65, 80, 1000} {
		msg := bytes.Repeat([]byte{byte(n % 251)}, n)
		wire, err := Encrypt(key, msg)
		if err != nil {
			t.Fatalf("size %d encrypt: %v", n, err)
		}
		got, err := Decrypt(key, wire)
		if err != nil {
			t.Fatalf("size %d decrypt: %v", n, err)
		}
		if !bytes.Equal(got, msg) {
			t.Fatalf("size %d round-trip mismatch", n)
		}
	}
}

func TestTamperDetection(t *testing.T) {
	key := vecKey(t)
	wire, err := Encrypt(key, []byte("tamper detection plaintext"))
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := base64.StdEncoding.DecodeString(wire)

	flip := func(pos int) string {
		mut := append([]byte(nil), raw...)
		mut[pos] ^= 0x01
		return base64.StdEncoding.EncodeToString(mut)
	}
	for name, pos := range map[string]int{
		"IV byte":   3,
		"CT byte":   IVSize + 10,
		"HMAC byte": len(raw) - 5,
	} {
		if _, err := Decrypt(key, flip(pos)); err != ErrBadHMAC {
			t.Fatalf("%s: want ErrBadHMAC, got %v", name, err)
		}
	}
}

func TestWrongKeyRejected(t *testing.T) {
	wire, err := Encrypt(vecKey(t), []byte("secret"))
	if err != nil {
		t.Fatal(err)
	}
	wrong := bytes.Repeat([]byte{0x41}, KeySize)
	if _, err := Decrypt(wrong, wire); err != ErrBadHMAC {
		t.Fatalf("want ErrBadHMAC for wrong key, got %v", err)
	}
}

func TestParseKey(t *testing.T) {
	valid := base64.StdEncoding.EncodeToString(vecKey(t))
	if _, err := ParseKey(valid); err != nil {
		t.Fatalf("valid key rejected: %v", err)
	}
	if _, err := ParseKey("  "); err != ErrNoKey {
		t.Fatalf("want ErrNoKey, got %v", err)
	}
	short := base64.StdEncoding.EncodeToString([]byte("sixteen bytes ok!"))
	if _, err := ParseKey(short); err == nil || !strings.Contains(err.Error(), "want 32") {
		t.Fatalf("want length error, got %v", err)
	}
	if _, err := ParseKey("!!!not-base64!!!"); err == nil {
		t.Fatal("bad base64 accepted")
	}
}

func TestUnpadPKCS7(t *testing.T) {
	if _, err := unpadPKCS7(bytes.Repeat([]byte{2}, 15)); err != ErrBadPad {
		t.Fatalf("non-block-aligned accepted: %v", err)
	}
	if _, err := unpadPKCS7(bytes.Repeat([]byte{16}, 16)); err != nil {
		t.Fatalf("full-block pad rejected: %v", err) // 16x0x10 = empty msg
	}
	bad := append([]byte("AAAAAAAAAAAAAA\x02"), 0x03) // pad byte 3, but only 2 padding bytes present
	if _, err := unpadPKCS7(bad); err != ErrBadPad {
		t.Fatalf("inconsistent padding accepted")
	}
}

func TestMessageEnvelope(t *testing.T) {
	key := vecKey(t)
	const uuid = "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"

	body, err := SealMessage(uuid, key, []byte(`{"action":"get_tasking"}`))
	if err != nil {
		t.Fatal(err)
	}
	// the whole request is one base64 blob; the UUID is inside it
	if decoded, err := base64.StdEncoding.DecodeString(body); err != nil {
		t.Fatalf("SealMessage body is not valid base64: %v", err)
	} else if string(decoded[:UUIDLen]) != uuid {
		t.Fatal("UUID not embedded as plaintext prefix inside the base64")
	}

	prefix, msg, err := OpenMessage(key, body)
	if err != nil {
		t.Fatal(err)
	}
	if prefix != uuid || string(msg) != `{"action":"get_tasking"}` {
		t.Fatalf("round trip mismatch: prefix=%q msg=%q", prefix, msg)
	}

	// Response without a UUID prefix must also open.
	blob, _ := Encrypt(key, []byte(`{"action":"get_tasking","tasks":[]}`))
	prefix, msg, err = OpenMessage(key, blob)
	if err != nil {
		t.Fatal(err)
	}
	if prefix != "" || string(msg) != `{"action":"get_tasking","tasks":[]}` {
		t.Fatalf("prefix-less response mismatch: prefix=%q msg=%q", prefix, msg)
	}
}

func TestUUIDValidation(t *testing.T) {
	if _, err := SealMessage("too-short", vecKey(t), []byte("x")); err == nil {
		t.Fatal("short UUID accepted")
	}
}
