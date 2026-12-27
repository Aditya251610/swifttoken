package benchmark

import (
	"encoding/base64"
	"os"
	"testing"
	"time"

	"github.com/Aditya251610/swifttoken/config"
	"github.com/Aditya251610/swifttoken/token"
	"github.com/Aditya251610/swifttoken/types"
	"github.com/golang-jwt/jwt/v5"
)

// Both libraries use the same 32-byte key and carry the same data. Every
// result is checked, so a call that fails stops the benchmark instead of
// being timed as a very fast success.

const secret = "bench-only-secret-key-of-32bytes"

var (
	now       = time.Now()
	expiresAt = now.Add(time.Hour)

	swiftPayload = types.Payload{
		Sub:         "user123",
		IssuedAt:    now.Unix(),
		ExpiresAt:   expiresAt.Unix(),
		Nonce:       "abc123",
		SessionID:   "sess1",
		Permissions: []string{"read", "write"},
		Sliding:     true,
	}
)

func TestMain(m *testing.M) {
	os.Setenv("SWIFTTOKEN_SECRET", secret)
	if err := config.LoadSecrets(); err != nil {
		panic(err)
	}
	os.Exit(m.Run())
}

// jwtClaims is the faster of the two ways golang-jwt takes claims
type jwtClaims struct {
	Nonce       string   `json:"nonce"`
	SessionID   string   `json:"session"`
	Permissions []string `json:"perm"`
	Sliding     bool     `json:"sliding"`
	jwt.RegisteredClaims
}

func structClaims() jwt.Claims {
	return jwtClaims{
		Nonce:       swiftPayload.Nonce,
		SessionID:   swiftPayload.SessionID,
		Permissions: swiftPayload.Permissions,
		Sliding:     swiftPayload.Sliding,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   swiftPayload.Sub,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(expiresAt),
		},
	}
}

func mapClaims() jwt.Claims {
	return jwt.MapClaims{
		"sub":     swiftPayload.Sub,
		"iat":     swiftPayload.IssuedAt,
		"exp":     swiftPayload.ExpiresAt,
		"nonce":   swiftPayload.Nonce,
		"session": swiftPayload.SessionID,
		"perm":    swiftPayload.Permissions,
		"sliding": swiftPayload.Sliding,
	}
}

func swiftToken(tb testing.TB) []byte {
	tok, err := token.GenerateToken(swiftPayload)
	if err != nil {
		tb.Fatal(err)
	}
	return tok
}

func checkSwift(tb testing.TB, tok []byte) {
	p, _, err := token.VerifyToken(tok)
	if err != nil {
		tb.Fatal(err)
	}
	if p.Sub != swiftPayload.Sub {
		tb.Fatalf("wrong subject %q", p.Sub)
	}
}

func signJWT(tb testing.TB, claims jwt.Claims) string {
	s, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
	if err != nil {
		tb.Fatal(err)
	}
	return s
}

func checkJWT(tb testing.TB, s string, into jwt.Claims) {
	key := func(*jwt.Token) (any, error) { return []byte(secret), nil }
	t, err := jwt.ParseWithClaims(s, into, key, jwt.WithValidMethods([]string{"HS256"}))
	if err != nil {
		tb.Fatal(err)
	}
	if sub, _ := t.Claims.GetSubject(); sub != swiftPayload.Sub {
		tb.Fatalf("wrong subject %q", sub)
	}
}

func BenchmarkGenerate(b *testing.B) {
	b.Run("SwiftToken/raw", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			swiftToken(b)
		}
	})
	// Base64 text, as it would travel in an HTTP header
	b.Run("SwiftToken/text", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_ = base64.RawURLEncoding.EncodeToString(swiftToken(b))
		}
	})
	b.Run("JWT/struct", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			signJWT(b, structClaims())
		}
	})
	b.Run("JWT/map", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			signJWT(b, mapClaims())
		}
	})
}

func BenchmarkVerify(b *testing.B) {
	b.Run("SwiftToken/raw", func(b *testing.B) {
		tok := swiftToken(b)
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			checkSwift(b, tok)
		}
	})
	b.Run("SwiftToken/text", func(b *testing.B) {
		text := base64.RawURLEncoding.EncodeToString(swiftToken(b))
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			tok, err := base64.RawURLEncoding.DecodeString(text)
			if err != nil {
				b.Fatal(err)
			}
			checkSwift(b, tok)
		}
	})
	b.Run("JWT/struct", func(b *testing.B) {
		s := signJWT(b, structClaims())
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			checkJWT(b, s, &jwtClaims{})
		}
	})
	b.Run("JWT/map", func(b *testing.B) {
		s := signJWT(b, mapClaims())
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			checkJWT(b, s, jwt.MapClaims{})
		}
	})
}

// Run with -v to see the sizes quoted in the README
func TestTokenSize(t *testing.T) {
	raw := swiftToken(t)
	text, signed := base64.RawURLEncoding.EncodeToString(raw), signJWT(t, structClaims())
	t.Logf("SwiftToken: %d bytes, %d characters as text. JWT: %d characters.", len(raw), len(text), len(signed))
	if len(text) >= len(signed) {
		t.Errorf("Expected SwiftToken (%d) to be smaller than the JWT (%d)", len(text), len(signed))
	}
}
