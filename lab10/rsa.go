package main

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"fmt"
)

func main() {
	privateKey, _ := rsa.GenerateKey(rand.Reader, 2048)
	publicKey := &privateKey.PublicKey

	message := []byte("Договор подписан")
	hash := sha256.Sum256(message)

	signature, _ := rsa.SignPKCS1v15(rand.Reader, privateKey, crypto.SHA256, hash[:])
	fmt.Printf("Подпись: %x\n", signature)

	err := rsa.VerifyPKCS1v15(publicKey, crypto.SHA256, hash[:], signature)
	if err == nil {
		fmt.Println("Подпись верна! Сообщение подлинное.")
	} else {
		fmt.Println("Подпись неверна! Сообщение подделано.")
	}
}