package chacha20poly1305

import "math/big"

// poly1305P is 2^130 - 5.
var poly1305P = func() *big.Int {
	p := new(big.Int).Lsh(big.NewInt(1), 130)
	return p.Sub(p, big.NewInt(5))
}()

// reverseBytes returns a reversed copy of b (converting little-endian to big-endian for big.Int).
func reverseBytes(b []byte) []byte {
	out := make([]byte, len(b))
	for i := range b {
		out[i] = b[len(b)-1-i]
	}
	return out
}

func clampR(r *[16]byte) {
	r[3] &= 15
	r[7] &= 15
	r[11] &= 15
	r[15] &= 15
	r[4] &= 252
	r[8] &= 252
	r[12] &= 252
}

// poly1305Sum computes the 16-byte Poly1305 MAC over msg using a one-time 32-byte key (RFC 8439 Section 2.5).
func poly1305Sum(msg []byte, key [32]byte) [16]byte {
	var rBytes [16]byte
	copy(rBytes[:], key[:16])
	clampR(&rBytes)

	r := new(big.Int).SetBytes(reverseBytes(rBytes[:]))
	s := new(big.Int).SetBytes(reverseBytes(key[16:32]))
	acc := big.NewInt(0)

	for offset := 0; offset < len(msg); offset += 16 {
		end := offset + 16
		if end > len(msg) {
			end = len(msg)
		}
		chunk := msg[offset:end]

		// Append 0x01 byte (in little-endian) so every block has a leading 1 bit above the chunk.
		blockLE := make([]byte, len(chunk)+1)
		copy(blockLE, chunk)
		blockLE[len(chunk)] = 0x01

		n := new(big.Int).SetBytes(reverseBytes(blockLE))
		acc.Add(acc, n)
		acc.Mul(acc, r)
		acc.Mod(acc, poly1305P)
	}

	acc.Add(acc, s)

	// Take the lowest 128 bits in little-endian order.
	var tag [16]byte
	accBytes := acc.Bytes() // big-endian
	for i := 0; i < 16 && i < len(accBytes); i++ {
		tag[i] = accBytes[len(accBytes)-1-i]
	}
	return tag
}
