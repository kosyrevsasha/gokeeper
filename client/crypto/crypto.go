// Package crypto provides symmetric encryption and decryption for the
// GoKeeper client. The key is derived from the user's master password,
// and the result is encoded in base64.
package crypto

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"

	"golang.org/x/crypto/argon2"
	"golang.org/x/crypto/chacha20poly1305"
)

// Header json object
type Header struct {
	V     int    `json:"v"`
	Alg   string `json:"alg"`
	Salt  string `json:"salt"`
	Nonce string `json:"nonce"`
}

const (
	saltLen   = 16
	keyLen    = 32
	argonTime = 3
	argonMem  = 128 * 1024
	argonPar  = 4
)

// deriveKey - building key for encryption
func deriveKey(password, salt []byte) []byte {
	return argon2.IDKey(password, salt, argonTime, argonMem, argonPar, keyLen)
}

// EncryptWithPassword encrypts plaintext using the master password.
// It returns the encrypted blob encoded in base64.
func EncryptWithPassword(password, plaintext []byte) (string, error) {
	salt := make([]byte, saltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	key := deriveKey(password, salt)
	aead, err := chacha20poly1305.NewX(key)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, chacha20poly1305.NonceSizeX)
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}

	hdr := Header{V: 1, Alg: "xchacha20poly1305",
		Salt:  base64.StdEncoding.EncodeToString(salt),
		Nonce: base64.StdEncoding.EncodeToString(nonce),
	}
	hdrJSON, _ := json.Marshal(hdr)
	ct := aead.Seal(nil, nonce, plaintext, hdrJSON)

	wrap := struct {
		H string `json:"h"`
		C string `json:"c"`
	}{
		H: string(hdrJSON),
		C: base64.StdEncoding.EncodeToString(ct),
	}
	out, _ := json.Marshal(wrap)
	return base64.StdEncoding.EncodeToString(out), nil
}

// DecryptWithPassword decrypts a base64-encoded encrypted blob using
// the master password and returns the plaintext.
func DecryptWithPassword(password []byte, blobB64 string) ([]byte, error) {
	raw, err := base64.StdEncoding.DecodeString(blobB64)
	if err != nil {
		return nil, err
	}
	var wrap struct {
		H string `json:"h"`
		C string `json:"c"`
	}
	if err := json.Unmarshal(raw, &wrap); err != nil {
		return nil, err
	}

	var hdr Header
	if err := json.Unmarshal([]byte(wrap.H), &hdr); err != nil {
		return nil, err
	}

	salt, _ := base64.StdEncoding.DecodeString(hdr.Salt)
	nonce, _ := base64.StdEncoding.DecodeString(hdr.Nonce)
	key := deriveKey(password, salt)
	aead, err := chacha20poly1305.NewX(key)
	if err != nil {
		return nil, err
	}

	ct, _ := base64.StdEncoding.DecodeString(wrap.C)
	return aead.Open(nil, nonce, ct, []byte(wrap.H))
}
