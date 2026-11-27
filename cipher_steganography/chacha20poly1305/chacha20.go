package chacha20poly1305

import (
	"encoding/binary"
	"math/bits"
)

// ChaCha20 constants: "expand 32-byte k" in little-endian uint32.
const (
	chachaConst0 = 0x61707865
	chachaConst1 = 0x3320646e
	chachaConst2 = 0x79622d32
	chachaConst3 = 0x6b206574
)

func quarterRound(s *[16]uint32, a, b, c, d int) {
	s[a] += s[b]
	s[d] = bits.RotateLeft32(s[d]^s[a], 16)

	s[c] += s[d]
	s[b] = bits.RotateLeft32(s[b]^s[c], 12)

	s[a] += s[b]
	s[d] = bits.RotateLeft32(s[d]^s[a], 8)

	s[c] += s[d]
	s[b] = bits.RotateLeft32(s[b]^s[c], 7)
}

// chacha20Block produces a 64-byte keystream block per RFC 8439 Section 2.3.
func chacha20Block(key [32]byte, counter uint32, nonce [12]byte) [64]byte {
	var initial [16]uint32
	initial[0] = chachaConst0
	initial[1] = chachaConst1
	initial[2] = chachaConst2
	initial[3] = chachaConst3

	for i := 0; i < 8; i++ {
		initial[4+i] = binary.LittleEndian.Uint32(key[i*4 : (i+1)*4])
	}
	initial[12] = counter
	initial[13] = binary.LittleEndian.Uint32(nonce[0:4])
	initial[14] = binary.LittleEndian.Uint32(nonce[4:8])
	initial[15] = binary.LittleEndian.Uint32(nonce[8:12])

	working := initial
	for i := 0; i < 10; i++ {
		// Column rounds
		quarterRound(&working, 0, 4, 8, 12)
		quarterRound(&working, 1, 5, 9, 13)
		quarterRound(&working, 2, 6, 10, 14)
		quarterRound(&working, 3, 7, 11, 15)
		// Diagonal rounds
		quarterRound(&working, 0, 5, 10, 15)
		quarterRound(&working, 1, 6, 11, 12)
		quarterRound(&working, 2, 7, 8, 13)
		quarterRound(&working, 3, 4, 9, 14)
	}

	var out [64]byte
	for i := 0; i < 16; i++ {
		binary.LittleEndian.PutUint32(out[i*4:(i+1)*4], working[i]+initial[i])
	}
	return out
}

// XORKeyStream encrypts or decrypts src using ChaCha20 starting at counter.
func XORKeyStream(key [32]byte, counter uint32, nonce [12]byte, src []byte) []byte {
	dst := make([]byte, len(src))
	for offset := 0; offset < len(src); offset += 64 {
		block := chacha20Block(key, counter, nonce)
		counter++

		n := len(src) - offset
		if n > 64 {
			n = 64
		}
		for i := 0; i < n; i++ {
			dst[offset+i] = src[offset+i] ^ block[i]
		}
	}
	return dst
}
