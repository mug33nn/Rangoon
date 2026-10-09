













package mythiccrypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
)

const (

	KeySize = 32

	IVSize = aes.BlockSize

	HMACSize = sha256.Size

	UUIDLen = 36
)

var (
	ErrNoKey     = errors.New("mythiccrypto: no AES key configured")
	ErrShortBlob = errors.New("mythiccrypto: encrypted blob too short")
	ErrBadHMAC   = errors.New("mythiccrypto: HMAC verification failed")
	ErrBadPad    = errors.New("mythiccrypto: invalid PKCS7 padding")
)



func ParseKey(encoded string) ([]byte, error) {
	encoded = strings.TrimSpace(encoded)
	if encoded == "" {
		return nil, ErrNoKey
	}
	key, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return nil, fmt.Errorf("mythiccrypto: decode key: %w", err)
	}
	if len(key) != KeySize {
		return nil, fmt.Errorf("mythiccrypto: key is %d bytes, want %d", len(key), KeySize)
	}
	return key, nil
}




func Encrypt(key, msg []byte) (string, error) {
	iv := make([]byte, IVSize)
	if _, err := rand.Read(iv); err != nil {
		return "", fmt.Errorf("mythiccrypto: random IV: %w", err)
	}
	raw, err := seal(key, iv, msg)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(raw), nil
}



func Decrypt(key []byte, wire string) ([]byte, error) {
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(wire))
	if err != nil {
		return nil, fmt.Errorf("mythiccrypto: decode blob: %w", err)
	}
	return open(key, raw)
}








func SealMessage(uuid string, key, msg []byte) (string, error) {
	uuid = strings.TrimSpace(uuid)
	if len(uuid) != UUIDLen {
		return "", fmt.Errorf("mythiccrypto: UUID must be %d characters, got %d", UUIDLen, len(uuid))
	}
	iv := make([]byte, IVSize)
	if _, err := rand.Read(iv); err != nil {
		return "", fmt.Errorf("mythiccrypto: random IV: %w", err)
	}
	raw, err := seal(key, iv, msg)
	if err != nil {
		return "", err
	}
	body := make([]byte, 0, UUIDLen+len(raw))
	body = append(body, uuid...)
	return base64.StdEncoding.EncodeToString(append(body, raw...)), nil
}







func OpenMessage(key []byte, wire string) (string, []byte, error) {
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(wire))
	if err != nil {
		return "", nil, fmt.Errorf("mythiccrypto: decode blob: %w", err)
	}
	prefix := ""
	if len(raw) > UUIDLen && hasUUIDPrefix(string(raw[:UUIDLen])) {
		prefix = string(raw[:UUIDLen])
		raw = raw[UUIDLen:]
	}
	msg, err := open(key, raw)
	if err != nil {
		return "", nil, err
	}
	return prefix, msg, nil
}

func hasUUIDPrefix(s string) bool {
	for _, i := range []int{8, 13, 18, 23} {
		if s[i] != '-' {
			return false
		}
	}
	return true
}


func seal(key, iv, msg []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	padded := padPKCS7(msg)
	ct := make([]byte, len(padded))
	cipher.NewCBCEncrypter(block, iv).CryptBlocks(ct, padded)

	mac := hmac.New(sha256.New, key)
	mac.Write(iv)
	mac.Write(ct)

	out := make([]byte, 0, IVSize+len(ct)+HMACSize)
	out = append(out, iv...)
	out = append(out, ct...)
	return append(out, mac.Sum(nil)...), nil
}

func open(key, raw []byte) ([]byte, error) {
	if len(raw) < IVSize+HMACSize+aes.BlockSize {
		return nil, ErrShortBlob
	}
	iv := raw[:IVSize]
	ct := raw[IVSize : len(raw)-HMACSize]
	tag := raw[len(raw)-HMACSize:]

	mac := hmac.New(sha256.New, key)
	mac.Write(iv)
	mac.Write(ct)
	if !hmac.Equal(mac.Sum(nil), tag) {
		return nil, ErrBadHMAC
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	if len(ct)%aes.BlockSize != 0 {
		return nil, ErrBadPad
	}
	pt := make([]byte, len(ct))
	cipher.NewCBCDecrypter(block, iv).CryptBlocks(pt, ct)
	return unpadPKCS7(pt)
}

func padPKCS7(msg []byte) []byte {
	pad := aes.BlockSize - len(msg)%aes.BlockSize
	out := make([]byte, len(msg)+pad)
	copy(out, msg)
	for i := len(msg); i < len(out); i++ {
		out[i] = byte(pad)
	}
	return out
}

func unpadPKCS7(pt []byte) ([]byte, error) {
	n := len(pt)
	if n == 0 || n%aes.BlockSize != 0 {
		return nil, ErrBadPad
	}
	pad := int(pt[n-1])
	if pad == 0 || pad > aes.BlockSize || pad > n {
		return nil, ErrBadPad
	}
	for _, b := range pt[n-pad:] {
		if int(b) != pad {
			return nil, ErrBadPad
		}
	}
	return pt[:n-pad], nil
}
