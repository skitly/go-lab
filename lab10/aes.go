package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
)

func encrypt(text, key string) string {
	block, _ := aes.NewCipher([]byte(key))
	gcm, _ := cipher.NewGCM(block)
	nonce := make([]byte, gcm.NonceSize())
	io.ReadFull(rand.Reader, nonce)
	ciphertext := gcm.Seal(nonce, nonce, []byte(text), nil)
	return hex.EncodeToString(ciphertext)
}

func decrypt(ciphertext, key string) string {
	data, _ := hex.DecodeString(ciphertext)
	block, _ := aes.NewCipher([]byte(key))
	gcm, _ := cipher.NewGCM(block)
	nonceSize := gcm.NonceSize()
	nonce, ciphertextBytes := data[:nonceSize], data[nonceSize:]
	plaintext, _ := gcm.Open(nil, nonce, ciphertextBytes, nil)
	return string(plaintext)
}

func main() {
	key := "12345678901234567890123456789012" // 32 байта
	text := "Секретное сообщение"

	fmt.Println("Оригинал:", text)
	encrypted := encrypt(text, key)
	fmt.Println("Зашифровано:", encrypted)

	decrypted := decrypt(encrypted, key)
	fmt.Println("Расшифровано:", decrypted)
}