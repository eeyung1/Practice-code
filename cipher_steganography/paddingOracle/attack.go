package paddingoracle

import (
	"crypto/aes"
	"errors"
)

var ErrInvalidCiphertext = errors.New("attack: ciphertext must be a non-empty multiple of 16 bytes")

// RecoverPlaintext decrypts an AES-128-CBC ciphertext without knowing the key,
// using only the padding oracle.
func RecoverPlaintext(oracle *Oracle, iv, ciphertext []byte) ([]byte, error) {
	if len(iv) != aes.BlockSize || len(ciphertext) == 0 || len(ciphertext)%aes.BlockSize != 0 {
		return nil, ErrInvalidCiphertext
	}

	var recovered []byte
	prevBlock := iv

	for offset := 0; offset < len(ciphertext); offset += aes.BlockSize {
		targetBlock := ciphertext[offset : offset+aes.BlockSize]
		plainBlock, err := decryptBlock(oracle, prevBlock, targetBlock)
		if err != nil {
			return nil, err
		}
		recovered = append(recovered, plainBlock...)
		prevBlock = targetBlock
	}

	return pkcs7Unpad(recovered, aes.BlockSize)
}

func decryptBlock(oracle *Oracle, prevBlock, targetBlock []byte) ([]byte, error) {
	middle := make([]byte, aes.BlockSize)
	plaintext := make([]byte, aes.BlockSize)
	forgedIV := make([]byte, aes.BlockSize)

	for pos := aes.BlockSize - 1; pos >= 0; pos-- {
		padVal := byte(aes.BlockSize - pos)

		// Lock all already-solved trailing bytes to padVal.
		for j := pos + 1; j < aes.BlockSize; j++ {
			forgedIV[j] = middle[j] ^ padVal
		}

		found := false
		for guess := 0; guess < 256; guess++ {
			forgedIV[pos] = byte(guess)
			if !oracle.CheckPadding(forgedIV, targetBlock) {
				continue
			}

			// Guard against false-positive multi-byte padding (e.g. [..., 2, 2])
			// when solving the final byte (pos == 15).
			if pos == aes.BlockSize-1 {
				forgedIV[pos-1] ^= 0x01
				stillValid := oracle.CheckPadding(forgedIV, targetBlock)
				forgedIV[pos-1] ^= 0x01
				if !stillValid {
					continue
				}
			}

			middle[pos] = byte(guess) ^ padVal
			plaintext[pos] = middle[pos] ^ prevBlock[pos]
			found = true
			break
		}

		if !found {
			return nil, ErrInvalidPadding
		}
	}

	return plaintext, nil
}
