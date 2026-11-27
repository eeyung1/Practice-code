package paddingoracle

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"io"
)

// Oracle simulates a server with a secret AES-128-CBC key that leaks
// whether a decrypted ciphertext has valid PKCS#7 padding.
type Oracle struct {
	key []byte
}

// NewOracle creates an Oracle with a random 16-byte AES-128 key.
func NewOracle() (*Oracle, error) {
	key := make([]byte, aes.BlockSize)
	if _, err := io.ReadFull(rand.Reader, key); err != nil {
		return nil, err
	}
	return &Oracle{key: key}, nil
}

// Encrypt pads plaintext with PKCS#7 and encrypts it using AES-128-CBC with a random IV.
func (o *Oracle) Encrypt(plaintext []byte) (iv, ciphertext []byte, err error) {
	padded, err := pkcs7Pad(plaintext, aes.BlockSize)
	if err != nil {
		return nil, nil, err
	}

	block, err := aes.NewCipher(o.key)
	if err != nil {
		return nil, nil, err
	}

	iv = make([]byte, aes.BlockSize)
	if _, err := io.ReadFull(rand.Reader, iv); err != nil {
		return nil, nil, err
	}

	ciphertext = make([]byte, len(padded))
	cipher.NewCBCEncrypter(block, iv).CryptBlocks(ciphertext, padded)
	return iv, ciphertext, nil
}

// CheckPadding decrypts (iv, ciphertext) and reports whether the PKCS#7 padding is valid.
func (o *Oracle) CheckPadding(iv, ciphertext []byte) bool {
	if len(iv) != aes.BlockSize || len(ciphertext) == 0 || len(ciphertext)%aes.BlockSize != 0 {
		return false
	}

	block, err := aes.NewCipher(o.key)
	if err != nil {
		return false
	}

	plaintext := make([]byte, len(ciphertext))
	cipher.NewCBCDecrypter(block, iv).CryptBlocks(plaintext, ciphertext)

	_, err = pkcs7Unpad(plaintext, aes.BlockSize)
	return err == nil
}
