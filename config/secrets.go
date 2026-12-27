package config

import (
	"os"

	"github.com/joho/godotenv"
)

var SecretKey []byte

const KeySize = 32

// publishedKey was the built-in key and the README example up to v1.0.0.
// Anyone can look it up, so it is refused.
const publishedKey = "12345678901234567890123456789012"

// LoadSecrets reads SWIFTTOKEN_SECRET from the environment or, if it is not set
// there, from .env in the working directory. Nothing else in that file is used.
// Call it once, before your app makes or checks tokens: it is not safe to call
// while other goroutines do.
//
// It returns an error, and leaves SecretKey as it was, unless the secret is
// exactly KeySize bytes and not the old example key. There is no default key:
// anyone could read it here and forge tokens.
func LoadSecrets() error {
	secret := findSecret()
	if len(secret) != KeySize {
		return ErrInvalidSecretKey
	}
	if secret == publishedKey {
		return ErrPublishedSecretKey
	}

	SecretKey = []byte(secret)
	return nil
}

func findSecret() string {
	const name = "SWIFTTOKEN_SECRET"
	if secret, ok := os.LookupEnv(name); ok {
		return secret
	}
	// Only this folder. The one above may be open to others, who could then
	// choose the key
	file, err := godotenv.Read(".env")
	if err != nil {
		return ""
	}
	return file[name]
}

var (
	ErrInvalidSecretKey   = &SecretKeyError{"SWIFTTOKEN_SECRET must be exactly 32 bytes"}
	ErrPublishedSecretKey = &SecretKeyError{"SWIFTTOKEN_SECRET is the old example key, which is public: make a new one with openssl rand -hex 16"}
)

type SecretKeyError struct {
	Msg string
}

func (e *SecretKeyError) Error() string {
	return e.Msg
}
