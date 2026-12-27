package config

import (
	"os"

	"github.com/joho/godotenv"
)

var SecretKey []byte

const KeySize = 32

// LoadSecrets reads SWIFTTOKEN_SECRET from the environment or a .env file.
// It returns ErrInvalidSecretKey, and leaves SecretKey as it was, unless the
// secret is exactly KeySize bytes. There is no default key: anyone could read
// it here and forge tokens.
func LoadSecrets() error {
	_ = godotenv.Load(".env")
	_ = godotenv.Load("../.env")

	envKey := os.Getenv("SWIFTTOKEN_SECRET")

	if len(envKey) != KeySize {
		return ErrInvalidSecretKey
	}

	SecretKey = []byte(envKey)
	return nil
}

var ErrInvalidSecretKey = &SecretKeyError{"SWIFTTOKEN_SECRET must be exactly 32 bytes"}

type SecretKeyError struct {
	Msg string
}

func (e *SecretKeyError) Error() string {
	return e.Msg
}
