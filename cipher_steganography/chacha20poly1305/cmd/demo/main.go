package main

import (
	"crypto/rand"
	"fmt"
	"io"
	"log"

	"chacha20poly1305"
)

func main() {
	var key [32]byte
	var nonce [12]byte
	if _, err := io.ReadFull(rand.Reader, key[:]); err != nil {
		log.Fatal(err)
	}
	if _, err := io.ReadFull(rand.Reader, nonce[:]); err != nil {
		log.Fatal(err)
	}

	aad := []byte("header:user=alice")
	plaintext := []byte("Authenticated secret payload")

	ct, tag := chacha20poly1305.Seal(key, nonce, plaintext, aad)

	fmt.Println("=== 2. ChaCha20-Poly1305 AEAD Demo ===")
	fmt.Printf("Ciphertext : %x\n", ct)
	fmt.Printf("Poly1305Tag: %x\n", tag)

	opened, err := chacha20poly1305.Open(key, nonce, ct, tag, aad)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Valid Open : %q\n", opened)

	// Flip 1 bit in the ciphertext (like an attacker probing a padding oracle)
	ct[0] ^= 0x01
	if _, err := chacha20poly1305.Open(key, nonce, ct, tag, aad); err != nil {
		fmt.Printf("Tampered   : rejected immediately (%v)\n", err)
	}
}
