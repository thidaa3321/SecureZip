package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"io"
	"os"

	"golang.org/x/crypto/argon2"
)

const (
	memory      = 64 * 1024 // 64 MB
	iterations  = 3
	parallelism = 2
	keyLength   = 32 // AES-256
	saltLength  = 16
)

func deriveKey(password string, salt []byte) []byte {
	return argon2.IDKey([]byte(password), salt, iterations, memory, parallelism, keyLength)
}

func generateSalt() ([]byte, error) {
	salt := make([]byte, saltLength)
	if _, err := rand.Read(salt); err != nil {
		return nil, err
	}
	return salt, nil
}

// EncryptFile encrypts the entire input file and writes: [salt][nonce][ciphertext] to outputPath.
// Note: this reads the whole input into memory. For very large files, convert to a streaming approach.
func EncryptFile(inputPath, outputPath, password string) error {
	inFile, err := os.Open(inputPath)
	if err != nil {
		return err
	}
	defer inFile.Close()

	outFile, err := os.Create(outputPath)
	if err != nil {
		return err
	}
	defer outFile.Close()

	// write salt
	salt, err := generateSalt()
	if err != nil {
		return err
	}
	if _, err := outFile.Write(salt); err != nil {
		return err
	}

	key := deriveKey(password, salt)
	block, err := aes.NewCipher(key)
	if err != nil {
		return err
	}
	aesgcm, err := cipher.NewGCM(block)
	if err != nil {
		return err
	}

	nonce := make([]byte, aesgcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return err
	}
	if _, err := outFile.Write(nonce); err != nil {
		return err
	}

	plaintext, err := io.ReadAll(inFile)
	if err != nil {
		return err
	}

	ciphertext := aesgcm.Seal(nil, nonce, plaintext, nil)
	if _, err := outFile.Write(ciphertext); err != nil {
		return err
	}

	return nil
}

// DecryptFile reads [salt][nonce][ciphertext] from inputPath, attempts to decrypt using password,
// and writes plaintext to outputPath. Returns an error on authentication failure.
func DecryptFile(inputPath, outputPath, password string) error {
	inFile, err := os.Open(inputPath)
	if err != nil {
		return err
	}
	defer inFile.Close()

	// read salt
	salt := make([]byte, saltLength)
	if _, err := io.ReadFull(inFile, salt); err != nil {
		return err
	}

	key := deriveKey(password, salt)

	block, err := aes.NewCipher(key)
	if err != nil {
		return err
	}
	aesgcm, err := cipher.NewGCM(block)
	if err != nil {
		return err
	}

	nonce := make([]byte, aesgcm.NonceSize())
	if _, err := io.ReadFull(inFile, nonce); err != nil {
		return err
	}

	ciphertext, err := io.ReadAll(inFile)
	if err != nil {
		return err
	}

	plaintext, err := aesgcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return errors.New("decryption failed: wrong password or corrupted file")
	}

	// Write plaintext to outputPath
	outFile, err := os.Create(outputPath)
	if err != nil {
		return err
	}
	defer outFile.Close()

	if _, err := outFile.Write(plaintext); err != nil {
		return err
	}
	return nil
}
