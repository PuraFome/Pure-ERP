package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
)

func NewOpaqueToken() (string, [32]byte, error) {
	var tokenHash [32]byte
	value := make([]byte, 32)
	if _, err := rand.Read(value); err != nil {
		return "", tokenHash, fmt.Errorf("generate opaque token: %w", err)
	}
	token := base64.RawURLEncoding.EncodeToString(value)
	return token, sha256.Sum256(value), nil
}

func HashOpaqueToken(token string) [32]byte {
	decoded, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil || len(decoded) != 32 {
		return sha256.Sum256(nil)
	}
	return sha256.Sum256(decoded)
}
