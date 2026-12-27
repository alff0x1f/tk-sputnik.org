package auth

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strconv"
	"strings"
)

const (
	hashAlgorithm  = "pbkdf2-sha256"
	hashIterations = 600_000
	saltSize       = 16
)

// dummyHash makes a login with an unknown username take as long as one with a wrong password.
var dummyHash = strings.Join([]string{
	hashAlgorithm, strconv.Itoa(hashIterations), encode(make([]byte, saltSize)), encode(make([]byte, sha256.Size)),
}, "$")

func encode(b []byte) string { return base64.RawStdEncoding.EncodeToString(b) }

// hashPassword returns "algorithm$iterations$salt$key", so the iterations can grow later.
func hashPassword(password string) (string, error) {
	salt := make([]byte, saltSize)
	_, _ = rand.Read(salt)
	key, err := pbkdf2.Key(sha256.New, password, salt, hashIterations, sha256.Size)
	if err != nil {
		return "", fmt.Errorf("derive key: %w", err)
	}
	return strings.Join([]string{hashAlgorithm, strconv.Itoa(hashIterations), encode(salt), encode(key)}, "$"), nil
}

func checkPassword(hash, password string) (bool, error) {
	parts := strings.Split(hash, "$")
	if len(parts) != 4 || parts[0] != hashAlgorithm {
		return false, fmt.Errorf("unknown password hash format")
	}
	iterations, err := strconv.Atoi(parts[1])
	if err != nil {
		return false, fmt.Errorf("parse iterations: %w", err)
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[2])
	if err != nil {
		return false, fmt.Errorf("decode salt: %w", err)
	}
	want, err := base64.RawStdEncoding.DecodeString(parts[3])
	if err != nil {
		return false, fmt.Errorf("decode key: %w", err)
	}
	got, err := pbkdf2.Key(sha256.New, password, salt, iterations, sha256.Size)
	if err != nil {
		return false, fmt.Errorf("derive key: %w", err)
	}
	return subtle.ConstantTimeCompare(got, want) == 1, nil
}
