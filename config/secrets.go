package config

import (
	"os"

	"github.com/joho/godotenv"
)

var SecretKey []byte

const KeySize = 32

// LoadSecrets reads SWIFTTOKEN_SECRET from the environment or, if it is not set
// there, from .env in the working directory or its parent. Nothing else in those
// files is used. Call it once, when your app starts.
//
// It returns ErrInvalidSecretKey, and leaves SecretKey as it was, unless the
// secret is exactly KeySize bytes. There is no default key: anyone could read
// it here and forge tokens.
func LoadSecrets() error {
	secret := findSecret()
	if len(secret) != KeySize {
		return ErrInvalidSecretKey
	}

	SecretKey = []byte(secret)
	return nil
}

func findSecret() string {
	const name = "SWIFTTOKEN_SECRET"
	if secret, ok := os.LookupEnv(name); ok {
		return secret
	}
	for _, path := range []string{".env", "../.env"} {
		if file, err := godotenv.Read(path); err == nil && file[name] != "" {
			return file[name]
		}
	}
	return ""
}

var ErrInvalidSecretKey = &SecretKeyError{"SWIFTTOKEN_SECRET must be exactly 32 bytes"}

type SecretKeyError struct {
	Msg string
}

func (e *SecretKeyError) Error() string {
	return e.Msg
}
