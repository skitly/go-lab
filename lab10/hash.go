package main

import (
	"crypto/md5"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/hex"
	"fmt"
)

func main() {
	text := "Привет, мир!"

	h256 := sha256.Sum256([]byte(text))
	fmt.Printf("SHA-256: %x\n", h256)

	hMD5 := md5.Sum([]byte(text))
	fmt.Printf("MD5:     %x\n", hMD5)

	h512 := sha512.Sum512([]byte(text))
	fmt.Printf("SHA-512: %x\n", h512)

	originalHash := hex.EncodeToString(h256[:])
	fmt.Println("Строка:  ", text)
	fmt.Println("Хэш:     ", originalHash)
	
	if originalHash == hex.EncodeToString(sha256.Sum256([]byte(text))[:]) {
		fmt.Println("Целостность подтверждена!")
	} else {
		fmt.Println("Данные повреждены!")
	}
}