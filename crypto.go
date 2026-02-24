package main

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/md5"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
)

func generateRandomBytes(size int) (string, error) {
	b := make([]byte, size)
	_, err := rand.Read(b)
	if err != nil {
		return "", err
	}

	return base64.StdEncoding.EncodeToString(b), nil
}

func deriveKey(password string, saltBase64 string, hashMode string) ([]byte, error) {
	salt, err := base64.StdEncoding.DecodeString(saltBase64)

	if err != nil {
		return nil, err
	}

	data := append(salt, []byte(password)...)

	var key []byte

	if hashMode == "SHA256" {
		hash := sha256.Sum256(data)
		key = hash[:]
	} else {
		hash := md5.Sum(data)
		key = append(hash[:], hash[:]...)
	}

	return key, nil
}

func pkcs7pad(data []byte, blockSize int) []byte {
	padding := blockSize - len(data)%blockSize
	padtext := bytes.Repeat([]byte{byte(padding)}, padding)

	return append(data, padtext...)
}

func encryptNote(key []byte, plaintext string) (string, string, error) {
	block, err := aes.NewCipher(key)

	if err != nil {
		return "", "", err
	}

	iv := make([]byte, aes.BlockSize)

	if _, err := rand.Read(iv); err != nil {
		return "", "", err
	}

	paddedData := pkcs7pad([]byte(plaintext), aes.BlockSize)

	ciphertext := make([]byte, len(paddedData))
	mode := cipher.NewCBCEncrypter(block, iv)
	mode.CryptBlocks(ciphertext, paddedData)

	return base64.StdEncoding.EncodeToString(iv), base64.StdEncoding.EncodeToString(ciphertext), nil
}

func computeIntegrityHash(ivBase64, ciphertextBase64, hashMode string) string {
	data := ivBase64 + ciphertextBase64

	if hashMode == "SHA256" {
		hash := sha256.Sum256([]byte(data))
		return hex.EncodeToString(hash[:])
	}

	hash := md5.Sum([]byte(data))
	return hex.EncodeToString(hash[:])
}
