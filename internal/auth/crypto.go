package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"math/big"
)

func RandomToken() (string, error) {
	buffer := make([]byte, 32)
	if _, err := rand.Read(buffer); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buffer), nil
}

func randomCode() (string, error) {
	value, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%06d", value.Int64()), nil
}

func (s *Store) hash(domain, value string) string {
	mac := hmac.New(sha256.New, s.codeSecret)
	mac.Write([]byte(domain))
	mac.Write([]byte{0})
	mac.Write([]byte(value))
	return hex.EncodeToString(mac.Sum(nil))
}

func (s *Store) SubjectHash(appID, openID string) string {
	mac := hmac.New(sha256.New, s.identitySecret)
	mac.Write([]byte(appID))
	mac.Write([]byte{0})
	mac.Write([]byte(openID))
	return hex.EncodeToString(mac.Sum(nil))
}
