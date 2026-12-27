package token

import (
	"errors"
	"time"

	"github.com/Aditya251610/swifttoken/crypto"
	"github.com/Aditya251610/swifttoken/encoder"
	"github.com/Aditya251610/swifttoken/types"
)

const (
	// slidingWindow is how close to expiry a sliding token asks for a refresh
	slidingWindow = 15 * time.Minute

	// clockSkew is how far ahead the clock of the server that issued a token may
	// be. Without it, a new token can be refused by the next server it reaches.
	clockSkew = 30 // seconds
)

// VerifyToken decrypts a token and checks its times. The second result is true
// when a sliding token is close to expiry and should be replaced.
func VerifyToken(token []byte) (*types.Payload, bool, error) {
	currTime := time.Now().Unix()
	var shouldRefresh bool
	decrypted, err := crypto.Decrypt(token)
	if err != nil {
		return nil, shouldRefresh, errors.New("failed to decrypt token")
	}

	payload, decodeErr := encoder.DecodePayload(decrypted)
	if decodeErr != nil {
		return nil, shouldRefresh, errors.New("failed to decode payload")
	}

	if !payload.IsValid() {
		return nil, shouldRefresh, errors.New("invalid payload structure")
	}

	if payload.IssuedAt > currTime+clockSkew || currTime >= payload.ExpiresAt {
		return nil, shouldRefresh, errors.New("token is in future or expired")
	}

	if payload.Sliding && time.Until(time.Unix(payload.ExpiresAt, 0)) <= slidingWindow {
		shouldRefresh = true
	}

	return &payload, shouldRefresh, nil

}
