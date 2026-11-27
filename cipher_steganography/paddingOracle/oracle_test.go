package paddingoracle

import (
	"testing"
)

func TestOracleValidAndTampered(t *testing.T) {
	oracle, err := NewOracle()
	if err != nil {
		t.Fatalf("NewOracle error: %v", err)
	}

	iv, ct, err := oracle.Encrypt([]byte("HELLO"))
	if err != nil {
		t.Fatalf("Encrypt error: %v", err)
	}

	if !oracle.CheckPadding(iv, ct) {
		t.Fatal("expected valid ciphertext to pass CheckPadding")
	}

	// Flipping the last byte of IV changes the last plaintext byte from 0x0b (11)
	// to 0x0a (10), which breaks PKCS#7 padding (since the preceding bytes are still 0x0b).
	tamperedIV := append([]byte(nil), iv...)
	tamperedIV[len(tamperedIV)-1] ^= 0x01
	if oracle.CheckPadding(tamperedIV, ct) {
		t.Fatal("expected tampered IV to fail CheckPadding")
	}
}

func TestOracleRejectsMalformedInputs(t *testing.T) {
	oracle, err := NewOracle()
	if err != nil {
		t.Fatalf("NewOracle error: %v", err)
	}

	if oracle.CheckPadding([]byte("short-iv"), make([]byte, 16)) {
		t.Fatal("expected short IV to return false")
	}
	if oracle.CheckPadding(make([]byte, 16), []byte{}) {
		t.Fatal("expected empty ciphertext to return false")
	}
	if oracle.CheckPadding(make([]byte, 16), []byte("not-16-bytes")) {
		t.Fatal("expected unaligned ciphertext to return false")
	}
}
