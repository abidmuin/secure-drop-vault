package main

import (
	"crypto/rand"
	"encoding/base64"
)

func generateRandomBytes(size int) (string, error) {
	b := make([]byte, size)
	_, err := rand.Read(b)
	if err != nil {
		return "", err
	}

	return base64.StdEncoding.EncodeToString(b), nil
}
