# 🔐 SwiftToken

**SwiftToken** is a blazing-fast, secure, and minimal token library for Go — designed as a lightweight and encrypted alternative to JWT.

---

## 🚀 Features

- 🔒 Uses [XChaCha20-Poly1305](https://pkg.go.dev/golang.org/x/crypto/chacha20poly1305) for encryption  
- ⚡ **3–5x faster** than HS256 JWTs ([benchmarks](#-benchmarks))  
- 📦 Compact binary payloads via [MessagePack](https://msgpack.org/)  
- 🔁 Sliding tokens: tells you when to issue a new one  
- ✅ Fully tested against real-world edge cases  
- 📊 Benchmark comparisons with standard JWT

---

## 📦 Installation

Ensure your Go version is **1.26+**, then:

```bash
go get github.com/Aditya251610/swifttoken@latest
```

Once your code imports it, run this too. It adds the packages SwiftToken needs, and the build fails without them:

```bash
go mod tidy
```
---

## ⚙️ Setup

SwiftToken requires a 32-byte secret key. There is no default: `config.LoadSecrets()` returns an error if the key is missing or not exactly 32 bytes.

Generate one (32 characters):

```bash
openssl rand -hex 16
```

### ✅ Option 1: Use `.env`

Create a `.env` file in the folder your app runs from. Only that folder is checked, and only this one setting is read:

```env
SWIFTTOKEN_SECRET=<your 32-character key>
```

### ✅ Option 2: Set it in the environment

```bash
export SWIFTTOKEN_SECRET=<your 32-character key>
```

Keep the key out of your code and out of git. Use the same key after a restart and on every server: a new key makes every existing token invalid.

---

## 🧪 Usage

```go
package main

import (
	"fmt"
	"log"
	"time"

	"github.com/Aditya251610/swifttoken/config"
	"github.com/Aditya251610/swifttoken/token"
	"github.com/Aditya251610/swifttoken/types"
)

func main() {
	// Load the key once, when your app starts. Stop if it is missing.
	if err := config.LoadSecrets(); err != nil {
		log.Fatal(err)
	}

	// 1. Generate a token
	tokenBytes, err := token.GenerateToken(types.Payload{
		Sub:         "user123",
		IssuedAt:    time.Now().Unix(),
		ExpiresAt:   time.Now().Add(30 * time.Minute).Unix(),
		SessionID:   "sess-xyz", // your own value for this login
		Permissions: []string{"read", "write"},
		Sliding:     true,
		Nonce:       "1234abcd", // your own random value for this token
	})
	if err != nil {
		log.Fatal(err)
	}

	// 2. Verify it
	payload, shouldRefresh, err := token.VerifyToken(tokenBytes)
	if err != nil {
		log.Fatal(err) // invalid, expired or tampered with. In a server, answer 401 instead
	}
	fmt.Println(payload.Sub, shouldRefresh) // user123 false
}
```

`tokenBytes` is raw binary. Use `base64.RawURLEncoding` to put it in a header or cookie.

---

## 🔁 Sliding Tokens

A sliding token tells you when it is close to expiry, so you can replace it.

```go
payload.Sliding = true
```

On verification, SwiftToken tells you to issue a new one (`shouldRefresh`) once 15 minutes or less remain. Give sliding tokens a longer lifetime than that, or every request will ask for a refresh.

A token issued up to 30 seconds in the future is still accepted, because servers' clocks differ a little.

---

## 🛡️ What you need to handle

A valid token proves that someone with your key made it and that it has not expired. The rest is up to your app:

- **Signing out.** A token works until it expires, even after a user signs out or loses it. Keep lifetimes short, or keep a list of ended `SessionID`s and check it.
- **Using a token once.** SwiftToken does not remember tokens it has seen. For single-use tokens, store each `Nonce` and refuse it the second time.
- **Different kinds of tokens.** Everything made with your key passes `VerifyToken`, so a password-reset token would pass as a login token. Check `Permissions`, and give each app its own key.
- **An end to sliding sessions.** If you keep replacing a sliding token, the session never ends. Store when it began and stop after a limit you choose.

---

## ✅ Testing

```bash
go test ./tests -v
```

All edge cases (tampering, expiration, etc.) are covered.

---

## ⚡ Benchmarks

```bash
go test -bench=. ./benchmarks -benchmem
```

| | SwiftToken | JWT (HS256) | |
|---|---|---|---|
| Generate | ~1.2 µs | ~4.0 µs | 3.3x faster |
| Verify | ~1.4 µs | ~5.8 µs | 4.2x faster |
| Allocations | 10 / 12 | 37 / 45 | generate / verify |
| Size | 144 characters | 248 characters | 42% smaller |

This compares SwiftToken as Base64 text with [golang-jwt](https://github.com/golang-jwt/jwt) using struct claims, its faster option. Raw bytes against map claims gives 4.9–5.1x. Medians of 10 runs with Go 1.27.5 on a 2.1 GHz Intel Xeon, so your numbers will differ.

HS256 only signs a token, so anyone can read what is inside. SwiftToken encrypts it.

> Earlier versions of this README claimed up to 70x. That benchmark never loaded a key, so it was timing errors rather than tokens.

---

## 🛠️ Roadmap

- [ ] CLI tool for generating/verifying tokens  
- [ ] Token revocation support (via Redis/DB)  
- [ ] Token introspection endpoint  
- [ ] Plug-in based storage backends  
- [ ] SDK for frontend/mobile apps

---

## 🤝 Contributing

1. ⭐ Star the repo  
2. 🍴 Fork it  
3. Create your feature branch:
   ```bash
   git checkout -b feat/my-feature
   ```
4. Commit your changes:
   ```bash
   git commit -m "✨ add feature"
   ```
5. Push and open a PR ✅

---

## 📄 License

MIT © [Aditya Sharma](https://github.com/Aditya251610)

---

> SwiftToken — built for developers who care about **performance**, **security**, and **simplicity** 🔐⚡
