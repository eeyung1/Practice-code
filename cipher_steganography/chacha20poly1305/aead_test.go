package chacha20poly1305

import (
	"bytes"
	"errors"
	"testing"
)

// RFC 8439 Section 2.5.2
func TestPoly1305RFC8439(t *testing.T) {
	var key [32]byte
	copy(key[:], mustHex(t, "85d6be7857556d337f4452fe42d506a80103808afb0db2fd4abff6af4149f51b"))
	msg := []byte("Cryptographic Forum Research Group")

	got := poly1305Sum(msg, key)
	want := mustHex(t, "a8061dc1305136c6c22b8baf0c0127a9")

	if !bytes.Equal(got[:], want) {
		t.Fatalf("poly1305 tag mismatch:\n got: %x\nwant: %x", got[:], want)
	}
}

// RFC 8439 Section 2.8.2
func TestAEADRFC8439(t *testing.T) {
	var key [32]byte
	copy(key[:], mustHex(t, "808182838485868788898a8b8c8d8e8f909192939495969798999a9b9c9d9e9f"))

	var nonce [12]byte
	copy(nonce[:], mustHex(t, "070000004041424344454647"))

	aad := mustHex(t, "50515253c0c1c2c3c4c5c6c7")
	plaintext := []byte("Ladies and Gentlemen of the class of '99: If I could offer you only one tip for the future, sunscreen would be it.")

	ct, tag := Seal(key, nonce, plaintext, aad)

	wantCT := mustHex(t,
		"d31a8d34648e60db7b86afbc53ef7ec2"+
			"a4aded51296e08fea9e2b5a736ee62d6"+
			"3dbea45e8ca9671282fafb69da92728b"+
			"1a71de0a9e060b2905d6a5b67ecd3b36"+
			"92ddbd7f2d778b8c9803aee328091b58"+
			"fab324e4fad675945585808b4831d7bc"+
			"3ff4def08e4b7a9de576d26586cec64b"+
			"6116")
	wantTag := mustHex(t, "1ae10b594f09e26a7e902ecbd0600691")

	if !bytes.Equal(ct, wantCT) {
		t.Fatalf("ciphertext mismatch:\n got: %x\nwant: %x", ct, wantCT)
	}
	if !bytes.Equal(tag[:], wantTag) {
		t.Fatalf("tag mismatch:\n got: %x\nwant: %x", tag[:], wantTag)
	}

	opened, err := Open(key, nonce, ct, tag, aad)
	if err != nil {
		t.Fatalf("Open error: %v", err)
	}
	if !bytes.Equal(opened, plaintext) {
		t.Fatalf("opened mismatch:\n got: %q\nwant: %q", opened, plaintext)
	}
}

func TestAEADRejectsTampering(t *testing.T) {
	var key [32]byte
	var nonce [12]byte
	key[0] = 42
	nonce[0] = 7

	aad := []byte("header-v1")
	plaintext := []byte("secret payload")
	ct, tag := Seal(key, nonce, plaintext, aad)

	// 1. Tamper with ciphertext
	badCT := append([]byte(nil), ct...)
	badCT[0] ^= 0x01
	if _, err := Open(key, nonce, badCT, tag, aad); !errors.Is(err, ErrAuthFailed) {
		t.Fatalf("expected ErrAuthFailed on tampered ciphertext, got %v", err)
	}

	// 2. Tamper with tag
	badTag := tag
	badTag[15] ^= 0x01
	if _, err := Open(key, nonce, ct, badTag, aad); !errors.Is(err, ErrAuthFailed) {
		t.Fatalf("expected ErrAuthFailed on tampered tag, got %v", err)
	}

	// 3. Tamper with AAD
	if _, err := Open(key, nonce, ct, tag, []byte("header-v2")); !errors.Is(err, ErrAuthFailed) {
		t.Fatalf("expected ErrAuthFailed on tampered AAD, got %v", err)
	}
}
