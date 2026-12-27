package tests

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Aditya251610/swifttoken/config"
	"github.com/Aditya251610/swifttoken/crypto"
	"github.com/Aditya251610/swifttoken/token"
	"github.com/Aditya251610/swifttoken/types"
)

const testSecret = "test-only-secret-key-of-32-bytes"

func TestMain(m *testing.M) {
	os.Setenv("SWIFTTOKEN_SECRET", testSecret)
	if err := config.LoadSecrets(); err != nil {
		panic(err)
	}
	os.Exit(m.Run())
}

// Helper to generate valid payloads
func validPayload(sliding bool, expiresOffset int64) types.Payload {
	now := time.Now().Unix()
	return types.Payload{
		Sub:         "user123",
		IssuedAt:    now,
		ExpiresAt:   now + expiresOffset,
		Nonce:       "test-nonce",
		SessionID:   "session-xyz",
		Permissions: []string{"read", "write"},
		Sliding:     sliding,
	}
}

// ✅ Basic working test
func TestGenerateAndVerifyToken(t *testing.T) {
	payload := validPayload(false, 1800)
	tokenBytes, err := token.GenerateToken(payload)
	if err != nil {
		t.Fatalf("GenerateToken failed: %v", err)
	}

	decodedPayload, shouldRefresh, err := token.VerifyToken(tokenBytes)
	if err != nil {
		t.Fatalf("VerifyToken failed: %v", err)
	}

	if decodedPayload.Sub != payload.Sub {
		t.Errorf("Sub mismatch: expected %s, got %s", payload.Sub, decodedPayload.Sub)
	}

	if shouldRefresh {
		t.Errorf("Expected shouldRefresh to be false")
	}
}

// 🔁 Sliding token nearing expiry should trigger refresh
func TestSlidingTokenTriggersRefresh(t *testing.T) {
	payload := validPayload(true, 600)
	tokenBytes, _ := token.GenerateToken(payload)
	_, shouldRefresh, _ := token.VerifyToken(tokenBytes)
	if !shouldRefresh {
		t.Errorf("Expected shouldRefresh to be true for sliding token")
	}
}

// 🔁 Sliding token far from expiry should not trigger refresh
func TestSlidingTokenNoRefresh(t *testing.T) {
	payload := validPayload(true, 3600)
	tokenBytes, _ := token.GenerateToken(payload)
	_, shouldRefresh, _ := token.VerifyToken(tokenBytes)
	if shouldRefresh {
		t.Errorf("Expected shouldRefresh to be false")
	}
}

// ❌ Expired token
func TestExpiredToken(t *testing.T) {
	payload := validPayload(false, -60)
	tokenBytes, _ := token.GenerateToken(payload)
	_, _, err := token.VerifyToken(tokenBytes)
	if err == nil {
		t.Errorf("Expected error for expired token")
	}
}

// ❌ Future-issued token
func TestFutureToken(t *testing.T) {
	now := time.Now().Unix()
	payload := types.Payload{
		Sub:         "future-user",
		IssuedAt:    now + 1000,
		ExpiresAt:   now + 2000,
		Nonce:       "nonce",
		SessionID:   "sid",
		Permissions: []string{"read"},
		Sliding:     false,
	}
	tokenBytes, _ := token.GenerateToken(payload)
	_, _, err := token.VerifyToken(tokenBytes)
	if err == nil {
		t.Errorf("Expected error for future-issued token")
	}
}

// ❌ Empty payload
func TestEmptyFieldsPayload(t *testing.T) {
	payload := types.Payload{}
	_, err := token.GenerateToken(payload)
	if err == nil {
		t.Errorf("Expected error for empty payload")
	}
}

// ❌ Invalid timestamps
func TestInvalidTimestamps(t *testing.T) {
	now := time.Now().Unix()
	payload := types.Payload{
		Sub:         "abc",
		IssuedAt:    now,
		ExpiresAt:   now - 100,
		Nonce:       "nonce",
		SessionID:   "sid",
		Permissions: []string{"admin"},
	}
	_, err := token.GenerateToken(payload)
	if err == nil {
		t.Errorf("Expected error for ExpiresAt < IssuedAt")
	}
}

// 🧪 Tampered token
func TestTamperedToken(t *testing.T) {
	payload := validPayload(false, 600)
	tokenBytes, _ := token.GenerateToken(payload)
	tokenBytes[5] ^= 0xFF // Flip one bit
	_, _, err := token.VerifyToken(tokenBytes)
	if err == nil {
		t.Errorf("Expected error for tampered token")
	}
}

// 🧪 Random bytes
func TestRandomBytesInput(t *testing.T) {
	random := []byte("garbage token data")
	_, _, err := token.VerifyToken(random)
	if err == nil {
		t.Errorf("Expected error for invalid token bytes")
	}
}

// 🧪 Large payload
func TestLargePayload(t *testing.T) {
	perms := make([]string, 0)
	for i := 0; i < 1000; i++ {
		perms = append(perms, "perm"+string(rune(i)))
	}
	payload := types.Payload{
		Sub:         "big-user",
		IssuedAt:    time.Now().Unix(),
		ExpiresAt:   time.Now().Add(time.Hour).Unix(),
		Nonce:       "big-nonce",
		SessionID:   "session-big",
		Permissions: perms,
	}
	_, err := token.GenerateToken(payload)
	if err != nil {
		t.Errorf("Expected large payload to be accepted, got error: %v", err)
	}
}

// 🔑 A missing or wrong-length secret must be an error, never a default key
func TestInvalidSecretIsRejected(t *testing.T) {
	before := bytes.Clone(config.SecretKey)
	for name, secret := range map[string]string{
		"missing":   "",
		"too short": testSecret[:31],
		"too long":  testSecret + "x",
	} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("SWIFTTOKEN_SECRET", secret)
			if err := config.LoadSecrets(); !errors.Is(err, config.ErrInvalidSecretKey) {
				t.Errorf("Expected ErrInvalidSecretKey, got %v", err)
			}
			if !bytes.Equal(config.SecretKey, before) {
				t.Errorf("A failed load must not change the key in use")
			}
		})
	}
}

// 🔑 Without a loaded secret, no token can be made or accepted
func TestNoSecretLoaded(t *testing.T) {
	tokenBytes, err := token.GenerateToken(validPayload(false, 600))
	if err != nil {
		t.Fatalf("GenerateToken failed: %v", err)
	}
	loaded := config.SecretKey
	t.Cleanup(func() { config.SecretKey = loaded })
	config.SecretKey = nil

	if _, err := token.GenerateToken(validPayload(false, 600)); err == nil {
		t.Errorf("Expected GenerateToken to fail without a secret")
	}
	if _, _, err := token.VerifyToken(tokenBytes); err == nil {
		t.Errorf("Expected VerifyToken to fail without a secret")
	}
}

// 🔑 A token made with another key must not verify
func TestWrongSecret(t *testing.T) {
	tokenBytes, err := token.GenerateToken(validPayload(false, 600))
	if err != nil {
		t.Fatalf("GenerateToken failed: %v", err)
	}
	loaded := config.SecretKey
	t.Cleanup(func() { config.SecretKey = loaded })
	config.SecretKey = []byte("another-secret-key-with-32-bytes")

	if _, _, err := token.VerifyToken(tokenBytes); err == nil {
		t.Errorf("Expected error for a token made with another key")
	}
}

// ⏰ A token is expired from the second it expires, as with a JWT
func TestExpiresOnTime(t *testing.T) {
	payload := validPayload(false, 0)
	payload.IssuedAt -= 10
	tokenBytes, err := token.GenerateToken(payload)
	if err != nil {
		t.Fatalf("GenerateToken failed: %v", err)
	}
	if _, _, err := token.VerifyToken(tokenBytes); err == nil {
		t.Errorf("Expected error at the expiry time")
	}
}

// ⏰ The issuing server's clock may be a little ahead, but not a lot
func TestClockSkew(t *testing.T) {
	for ahead, accepted := range map[int64]bool{5: true, 60: false} {
		payload := validPayload(false, 1800)
		payload.IssuedAt += ahead
		tokenBytes, err := token.GenerateToken(payload)
		if err != nil {
			t.Fatalf("GenerateToken failed: %v", err)
		}
		if _, _, err := token.VerifyToken(tokenBytes); (err == nil) != accepted {
			t.Errorf("Issued %d seconds ahead: expected accepted=%v, got %v", ahead, accepted, err)
		}
	}
}

// 🤫 A library must not write to the output of the app that uses it
func TestPrintsNothing(t *testing.T) {
	stdout := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = w
	_, _ = token.GenerateToken(types.Payload{})
	_ = config.LoadSecrets()
	os.Stdout = stdout
	w.Close()
	if out, _ := io.ReadAll(r); len(out) > 0 {
		t.Errorf("Expected no output, got %q", out)
	}
}

// 📄 Only the secret is taken from .env. Other settings there are not ours to load
func TestDotEnv(t *testing.T) {
	loaded := config.SecretKey
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		config.SecretKey = loaded
		_ = os.Chdir(dir)
	})
	const inFile, other = "secret-key-from-the-dotenv-file!", "SWIFTTOKEN_TEST_OTHER"
	t.Setenv("SWIFTTOKEN_SECRET", "") // so that it is put back after the test
	os.Unsetenv("SWIFTTOKEN_SECRET")

	app := t.TempDir()
	if err := os.WriteFile(filepath.Join(app, ".env"), []byte("SWIFTTOKEN_SECRET="+inFile+"\n"+other+"=1\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(app); err != nil {
		t.Fatal(err)
	}
	if err := config.LoadSecrets(); err != nil {
		t.Fatalf("LoadSecrets failed: %v", err)
	}
	if string(config.SecretKey) != inFile {
		t.Errorf("Expected the key from .env, got %q", config.SecretKey)
	}
	if _, set := os.LookupEnv(other); set {
		t.Errorf("LoadSecrets must not load other settings from .env")
	}

	// The folder above may be open to others, who could then choose the key
	below := filepath.Join(app, "below")
	if err := os.Mkdir(below, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(below); err != nil {
		t.Fatal(err)
	}
	if err := config.LoadSecrets(); err == nil {
		t.Errorf("LoadSecrets must not take a key from the folder above")
	}
}

// 🧪 Whatever arrives, VerifyToken must refuse it without a panic.
func FuzzVerifyToken(f *testing.F) {
	tokenBytes, err := token.GenerateToken(validPayload(true, 1800))
	if err != nil {
		f.Fatal(err)
	}
	// The 16-byte tag is wiped, so the fuzzer cannot get back to the real token
	// by undoing a small change
	f.Add([]byte{})
	f.Add(tokenBytes[:len(tokenBytes)-crypto.TagSize])
	f.Add(append(bytes.Clone(tokenBytes[:len(tokenBytes)-crypto.TagSize]), make([]byte, crypto.TagSize)...))
	f.Fuzz(func(t *testing.T, data []byte) {
		if _, _, err := token.VerifyToken(data); err == nil {
			t.Errorf("Accepted a token it did not make: %x", data)
		}
	})
}

// 🔓 The old example key is public, so a token made with it proves nothing
func TestPublishedKeyIsRejected(t *testing.T) {
	before := bytes.Clone(config.SecretKey)
	t.Setenv("SWIFTTOKEN_SECRET", "12345678901234567890123456789012")
	if err := config.LoadSecrets(); err == nil {
		t.Errorf("Expected the published key to be refused")
	}
	if !bytes.Equal(config.SecretKey, before) {
		config.SecretKey = before
		t.Errorf("A refused key must not come into use")
	}
}
