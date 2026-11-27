package paddingoracle

import (
	"bytes"
	"testing"
)

func TestRecoverPlaintext(t *testing.T) {
	oracle, err := NewOracle()
	if err != nil {
		t.Fatalf("NewOracle error: %v", err)
	}

	cases := []struct {
		name      string
		plaintext []byte
	}{
		{"empty", []byte{}},
		{"short", []byte("HELLO")},
		{"exact_16_bytes", []byte("0123456789ABCDEF")},
		{"multi_block_secret", []byte("Cooking MC's like a pound of bacon — Cryptopals!")},
		{"trailing_02_02_edge_case", append(bytes.Repeat([]byte("A"), 14), 0x02, 0x02)},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			iv, ct, err := oracle.Encrypt(tc.plaintext)
			if err != nil {
				t.Fatalf("Encrypt error: %v", err)
			}

			got, err := RecoverPlaintext(oracle, iv, ct)
			if err != nil {
				t.Fatalf("RecoverPlaintext error: %v", err)
			}

			if !bytes.Equal(got, tc.plaintext) {
				t.Fatalf("got %q (%x), want %q (%x)", got, got, tc.plaintext, tc.plaintext)
			}
		})
	}
}
