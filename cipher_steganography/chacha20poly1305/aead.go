package chacha20poly1305

import (
	"crypto/subtle"
	"encoding/binary"
	"errors"
)

var ErrAuthFailed = errors.New("chacha20poly1305: message authentication failed")

func poly1305KeyGen(key [32]byte, nonce [12]byte) [32]byte {
	block := chacha20Block(key, 0, nonce)
	var oneTimeKey [32]byte
	copy(oneTimeKey[:], block[:32])
	return oneTimeKey
}

func pad16(buf []byte) []byte {
	rem := len(buf) % 16
	if rem == 0 {
		return nil
	}
	return make([]byte, 16-rem)
}

func buildMacData(aad, ciphertext []byte) []byte {
	var macData []byte
	macData = append(macData, aad...)
	macData = append(macData, pad16(aad)...)
	macData = append(macData, ciphertext...)
	macData = append(macData, pad16(ciphertext)...)

	var lenBuf [16]byte
	binary.LittleEndian.PutUint64(lenBuf[0:8], uint64(len(aad)))
	binary.LittleEndian.PutUint64(lenBuf[8:16], uint64(len(ciphertext)))
	macData = append(macData, lenBuf[:]...)
	return macData
}

// Seal encrypts plaintext and authenticates both plaintext and aad using ChaCha20-Poly1305 (RFC 8439 Section 2.8).
func Seal(key [32]byte, nonce [12]byte, plaintext, aad []byte) (ciphertext []byte, tag [16]byte) {
	otk := poly1305KeyGen(key, nonce)
	ciphertext = XORKeyStream(key, 1, nonce, plaintext)
	tag = poly1305Sum(buildMacData(aad, ciphertext), otk)
	return ciphertext, tag
}

// Open verifies the Poly1305 tag in constant time before decrypting ciphertext.
func Open(key [32]byte, nonce [12]byte, ciphertext []byte, tag [16]byte, aad []byte) ([]byte, error) {
	otk := poly1305KeyGen(key, nonce)
	expectedTag := poly1305Sum(buildMacData(aad, ciphertext), otk)

	if subtle.ConstantTimeCompare(expectedTag[:], tag[:]) != 1 {
		return nil, ErrAuthFailed
	}

	return XORKeyStream(key, 1, nonce, ciphertext), nil
}
