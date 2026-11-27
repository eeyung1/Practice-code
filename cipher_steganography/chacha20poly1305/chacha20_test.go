package chacha20poly1305

import (
	"bytes"
	"encoding/hex"
	"testing"
)

func mustHex(t *testing.T, s string) []byte {
	t.Helper()
	b, err := hex.DecodeString(s)
	if err != nil {
		t.Fatalf("hex decode failed: %v", err)
	}
	return b
}

// RFC 8439 Section 2.1.1
func TestQuarterRoundRFC8439(t *testing.T) {
	var state [16]uint32
	state[0] = 0x11111111
	state[1] = 0x01020304
	state[2] = 0x9b8d6f43
	state[3] = 0x01234567

	quarterRound(&state, 0, 1, 2, 3)

	want := [4]uint32{0xea2a92f4, 0xcb1cf8ce, 0x4581472e, 0x5881c4bb}
	got := [4]uint32{state[0], state[1], state[2], state[3]}
	if got != want {
		t.Fatalf("quarterRound got %08x, want %08x", got, want)
	}
}

// RFC 8439 Section 2.3.2
func TestChaCha20BlockRFC8439(t *testing.T) {
	var key [32]byte
	for i := range key {
		key[i] = byte(i)
	}
	nonce := [12]byte{0x00, 0x00, 0x00, 0x09, 0x00, 0x00, 0x00, 0x4a, 0x00, 0x00, 0x00, 0x00}

	got := chacha20Block(key, 1, nonce)
	want := mustHex(t,
		"10f1e7e4d13b5915500fdd1fa32071c4"+
			"c7d1f4c733c068030422aa9ac3d46c4e"+
			"d2826446079faa0914c2d705d98b02a2"+
			"b5129cd1de164eb9cbd083e8a2503c4e")

	if !bytes.Equal(got[:], want) {
		t.Fatalf("chacha20Block mismatch:\n got: %x\nwant: %x", got[:], want)
	}
}

// RFC 8439 Section 2.4.2
func TestChaCha20EncryptDecryptRFC8439(t *testing.T) {
	var key [32]byte
	for i := range key {
		key[i] = byte(i)
	}
	nonce := [12]byte{0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x4a, 0x00, 0x00, 0x00, 0x00}
	plaintext := []byte("Ladies and Gentlemen of the class of '99: If I could offer you only one tip for the future, sunscreen would be it.")

	got := XORKeyStream(key, 1, nonce, plaintext)
	want := mustHex(t,
		"6e2e359a2568f98041ba0728dd0d6981"+
			"e97e7aec1d4360c20a27afccfd9fae0b"+
			"f91b65c5524733ab8f593dabcd62b357"+
			"1639d624e65152ab8f530c359f0861d8"+
			"07ca0dbf500d6a6156a38e088a22b65e"+
			"52bc514d16ccf806818ce91ab7793736"+
			"5af90bbf74a35be6b40b8eedf2785e42"+
			"874d")

	if !bytes.Equal(got, want) {
		t.Fatalf("ciphertext mismatch:\n got: %x\nwant: %x", got, want)
	}

	decrypted := XORKeyStream(key, 1, nonce, got)
	if !bytes.Equal(decrypted, plaintext) {
		t.Fatalf("decrypted mismatch:\n got: %q\nwant: %q", decrypted, plaintext)
	}
}
