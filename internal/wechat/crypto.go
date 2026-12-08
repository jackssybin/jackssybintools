package wechat

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"io"
	"sort"
	"strings"
)

func messageSignature(parts ...string) string {
	sorted := append([]string(nil), parts...)
	sort.Strings(sorted)
	digest := sha1.Sum([]byte(strings.Join(sorted, "")))
	return hex.EncodeToString(digest[:])
}

func validSignature(expected, actual string) bool {
	return hmac.Equal([]byte(strings.ToLower(expected)), []byte(strings.ToLower(actual)))
}

func decodeAESKey(encoded string) ([]byte, error) {
	if len(encoded) != 43 {
		return nil, fmt.Errorf("EncodingAESKey must contain 43 characters")
	}
	key, err := base64.StdEncoding.DecodeString(encoded + "=")
	if err != nil || len(key) != 32 {
		return nil, fmt.Errorf("invalid EncodingAESKey")
	}
	return key, nil
}

func decryptMessage(key []byte, encoded, expectedAppID string) ([]byte, error) {
	ciphertext, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return nil, err
	}
	plaintext, err := decryptCBC(key, ciphertext)
	if err != nil {
		return nil, err
	}
	if len(plaintext) < 20 {
		return nil, fmt.Errorf("decrypted message is too short")
	}
	length := int(binary.BigEndian.Uint32(plaintext[16:20]))
	if length < 0 || 20+length > len(plaintext) {
		return nil, fmt.Errorf("invalid decrypted message length")
	}
	if string(plaintext[20+length:]) != expectedAppID {
		return nil, fmt.Errorf("decrypted AppID does not match")
	}
	return plaintext[20 : 20+length], nil
}

func encryptMessage(key []byte, plaintext []byte, appID string) (string, error) {
	random := make([]byte, 16)
	if _, err := io.ReadFull(rand.Reader, random); err != nil {
		return "", err
	}
	buffer := make([]byte, 0, 20+len(plaintext)+len(appID)+32)
	buffer = append(buffer, random...)
	length := make([]byte, 4)
	binary.BigEndian.PutUint32(length, uint32(len(plaintext)))
	buffer = append(buffer, length...)
	buffer = append(buffer, plaintext...)
	buffer = append(buffer, []byte(appID)...)
	ciphertext, err := encryptCBC(key, buffer)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

func decryptCBC(key, ciphertext []byte) ([]byte, error) {
	if len(ciphertext) == 0 || len(ciphertext)%aes.BlockSize != 0 {
		return nil, fmt.Errorf("invalid AES ciphertext length")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	plaintext := make([]byte, len(ciphertext))
	cipher.NewCBCDecrypter(block, key[:aes.BlockSize]).CryptBlocks(plaintext, ciphertext)
	padding := int(plaintext[len(plaintext)-1])
	if padding == 0 || padding > 32 || padding > len(plaintext) {
		return nil, fmt.Errorf("invalid AES padding")
	}
	for _, value := range plaintext[len(plaintext)-padding:] {
		if int(value) != padding {
			return nil, fmt.Errorf("invalid AES padding")
		}
	}
	return plaintext[:len(plaintext)-padding], nil
}

func encryptCBC(key, plaintext []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	padding := aes.BlockSize - len(plaintext)%aes.BlockSize
	padded := make([]byte, len(plaintext)+padding)
	copy(padded, plaintext)
	for index := len(plaintext); index < len(padded); index++ {
		padded[index] = byte(padding)
	}
	ciphertext := make([]byte, len(padded))
	cipher.NewCBCEncrypter(block, key[:aes.BlockSize]).CryptBlocks(ciphertext, padded)
	return ciphertext, nil
}

func (s *Service) sealReceipt(plaintext string) (string, error) {
	key := sha256.Sum256(append([]byte("wechat-receipt-encryption"), s.receiptSecret...))
	block, err := aes.NewCipher(key[:])
	if err != nil {
		return "", err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, aead.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}
	ciphertext := aead.Seal(nonce, nonce, []byte(plaintext), nil)
	return base64.RawStdEncoding.EncodeToString(ciphertext), nil
}

func (s *Service) openReceipt(encoded string) (string, error) {
	key := sha256.Sum256(append([]byte("wechat-receipt-encryption"), s.receiptSecret...))
	block, err := aes.NewCipher(key[:])
	if err != nil {
		return "", err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	ciphertext, err := base64.RawStdEncoding.DecodeString(encoded)
	if err != nil || len(ciphertext) < aead.NonceSize() {
		return "", fmt.Errorf("invalid encrypted receipt")
	}
	plaintext, err := aead.Open(nil, ciphertext[:aead.NonceSize()], ciphertext[aead.NonceSize():], nil)
	return string(plaintext), err
}
