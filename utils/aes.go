package utils

import (
    "crypto/aes"
    "crypto/cipher"
    "crypto/rand"
    "encoding/base64"

    "io"
)

func AESEncrypt(plainText string, key []byte) (string, error) {

    // Create AES cipher
    block, err := aes.NewCipher(key)
    if err != nil {
        return "", err
    }

    // Create GCM mode
    gcm, err := cipher.NewGCM(block)
    if err != nil {
        return "", err
    }

    // Generate a random nonce
    nonce := make([]byte, gcm.NonceSize())

    if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
        return "", err
    }

    // Encrypt the original text
    encrypted := gcm.Seal(nonce, nonce, []byte(plainText), nil)

    // Convert encrypted bytes into a string
    return base64.StdEncoding.EncodeToString(encrypted), nil
}