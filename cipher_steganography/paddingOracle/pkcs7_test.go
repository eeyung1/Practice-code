package paddingoracle

import (
	"bytes"
	"errors"
	"testing"
)

func TestPKCS7RoundTrip(t *testing.T) {
	const blockSize = 16

	cases := []struct {
		name      string
		input     []byte
		wantPadTo int
	}{
		{"empty", []byte{}, 16},
		{"short", []byte("HELLO"), 16},
		{"one_short_of_block", bytes.Repeat([]byte("A"), 15), 16},
		{"exact_block", bytes.Repeat([]byte("A"), 16), 32},
		{"multi_block", bytes.Repeat([]byte("B"), 20), 32},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			padded, err := pkcs7Pad(tc.input, blockSize)
			if err != nil {
				t.Fatalf("pkcs7Pad error: %v", err)
			}
			if len(padded) != tc.wantPadTo {
				t.Fatalf("got padded len %d, want %d", len(padded), tc.wantPadTo)
			}

			unpadded, err := pkcs7Unpad(padded, blockSize)
			if err != nil {
				t.Fatalf("pkcs7Unpad error: %v", err)
			}
			if !bytes.Equal(unpadded, tc.input) {
				t.Fatalf("got %q, want %q", unpadded, tc.input)
			}
		})
	}
}

func TestPKCS7UnpadInvalid(t *testing.T) {
	const blockSize = 16

	cases := []struct {
		name string
		data []byte
	}{
		{"empty", []byte{}},
		{"not_block_aligned", []byte("12345")},
		{"zero_pad_byte", append(bytes.Repeat([]byte("A"), 15), 0x00)},
		{"pad_exceeds_block", append(bytes.Repeat([]byte("A"), 15), 0x11)},
		{"mismatched_pad_bytes", append(bytes.Repeat([]byte("A"), 13), 0x03, 0x03, 0x02)},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := pkcs7Unpad(tc.data, blockSize)
			if !errors.Is(err, ErrInvalidPadding) {
				t.Fatalf("got err %v, want ErrInvalidPadding", err)
			}
		})
	}
}
