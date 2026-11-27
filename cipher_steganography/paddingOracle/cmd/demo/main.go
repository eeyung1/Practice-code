package main

import (
	"fmt"
	"log"

	paddingoracle "paddingOracle"
)

func main() {
	oracle, err := paddingoracle.NewOracle()
	if err != nil {
		log.Fatal(err)
	}

	secret := []byte("Top secret: launch code is 9942!")
	iv, ct, err := oracle.Encrypt(secret)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("=== 1. AES-128-CBC Padding Oracle Demo ===")
	fmt.Printf("IV         : %x\n", iv)
	fmt.Printf("Ciphertext : %x (%d bytes)\n", ct, len(ct))

	recovered, err := paddingoracle.RecoverPlaintext(oracle, iv, ct)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Recovered  : %q (without knowing the key!)\n", recovered)
}
