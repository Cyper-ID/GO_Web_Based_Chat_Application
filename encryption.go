package main

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"io"
)

var encryptionKey = []byte("123456789012345678901234")

func pkcs7Pad(data []byte, blockSize int) []byte {
	padding := blockSize - len(data)%blockSize
	padtext := bytes.Repeat([]byte{byte(padding)}, padding)
	return append(data, padtext...)
}

func pkcs7Unpad(data []byte, blockSize int) ([]byte, error) {
	if len(data) == 0 {
		return nil, errors.New("data too short")
	}
	padding := int(data[len(data)-1])
	if padding > blockSize || padding == 0 {
		return nil, errors.New("invalid padding")
	}
	for i := len(data) - padding; i < len(data); i++ {
		if data[i] != byte(padding) {
			return nil, errors.New("invalid padding")
		}
	}
	return data[:len(data)-padding], nil
}

func encrypt(plaintext string) ([]byte, error) {
	if len(encryptionKey) != 24 {
		return nil, errors.New("key must be exactly 24 bytes for AES-192")
	}

	iv := make([]byte, aes.BlockSize)
	if _, err := io.ReadFull(rand.Reader, iv); err != nil {
		return nil, err
	}

	block, err := aes.NewCipher(encryptionKey)
	if err != nil {
		return nil, err
	}

	plaintextBytes := []byte(plaintext)
	paddedPlaintext := pkcs7Pad(plaintextBytes, aes.BlockSize)

	ciphertext := make([]byte, len(paddedPlaintext))
	mode := cipher.NewCBCEncrypter(block, iv)
	mode.CryptBlocks(ciphertext, paddedPlaintext)

	return append(iv, ciphertext...), nil
}

func decrypt(ciphertext []byte) (string, error) {
	if len(encryptionKey) != 24 {
		return "", errors.New("key must be exactly 24 bytes for AES-192")
	}

	if len(ciphertext) < aes.BlockSize {
		return "", errors.New("ciphertext too short")
	}

	iv := ciphertext[:aes.BlockSize]
	actualCiphertext := ciphertext[aes.BlockSize:]

	block, err := aes.NewCipher(encryptionKey)
	if err != nil {
		return "", err
	}

	mode := cipher.NewCBCDecrypter(block, iv)
	paddedPlaintext := make([]byte, len(actualCiphertext))
	mode.CryptBlocks(paddedPlaintext, actualCiphertext)

	plaintextBytes, err := pkcs7Unpad(paddedPlaintext, aes.BlockSize)
	if err != nil {
		return "", err
	}

	return string(plaintextBytes), nil
}

// Encrypt wraps the encrypt function for external use
func Encrypt(plaintext string) ([]byte, error) {
	return encrypt(plaintext)
}

// Decrypt wraps the decrypt function for external use
func Decrypt(ciphertext []byte) (string, error) {
	return decrypt(ciphertext)
}
