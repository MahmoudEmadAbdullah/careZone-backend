// Package tokens implements minimal HS256 JWT signing/verification using only
// the standard library. Good enough when you don't need RS256 or fancy claim
// validation — and it keeps the dep tree small.
package tokens

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"time"
)

// SignOptions controls token issuance.
type SignOptions struct {
	ExpiresIn time.Duration // 0 = no exp claim
}

// Sign issues an HS256 JWT. payload may carry any JSON-serializable claims.
// "iat" is added automatically; "exp" is added when opts.ExpiresIn > 0.
func Sign(payload map[string]any, opts SignOptions) (string, error) {
	if payload == nil {
		return "", errors.New("payload is required")
	}
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		return "", errors.New("JWT_SECRET is not set")
	}

	claims := make(map[string]any, len(payload)+2)
	for k, v := range payload {
		claims[k] = v
	}
	now := time.Now()
	if _, ok := claims["iat"]; !ok {
		claims["iat"] = now.Unix()
	}
	if opts.ExpiresIn > 0 {
		claims["exp"] = now.Add(opts.ExpiresIn).Unix()
	}

	headerJSON, _ := json.Marshal(map[string]string{"alg": "HS256", "typ": "JWT"})
	payloadJSON, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}

	signing := encode(headerJSON) + "." + encode(payloadJSON)
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(signing))
	return signing + "." + encode(mac.Sum(nil)), nil
}

// Verify validates a token's HS256 signature and returns the claims.
// Returns (nil, nil) when the token is malformed, signature-invalid, or
// expired — matching how the existing Nest auth flow treats invalid tokens.
func Verify(token string) (map[string]any, error) {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		return nil, errors.New("JWT_SECRET is not set")
	}
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return nil, nil
	}

	signing := parts[0] + "." + parts[1]
	expected, err := decode(parts[2])
	if err != nil {
		return nil, nil
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(signing))
	if !hmac.Equal(mac.Sum(nil), expected) {
		return nil, nil
	}

	headerBytes, err := decode(parts[0])
	if err != nil {
		return nil, nil
	}
	var header map[string]string
	if err := json.Unmarshal(headerBytes, &header); err != nil {
		return nil, nil
	}
	if !strings.EqualFold(header["alg"], "HS256") {
		return nil, nil
	}

	payloadBytes, err := decode(parts[1])
	if err != nil {
		return nil, nil
	}
	var claims map[string]any
	if err := json.Unmarshal(payloadBytes, &claims); err != nil {
		return nil, nil
	}
	if exp, ok := claims["exp"].(float64); ok {
		if time.Now().Unix() >= int64(exp) {
			return nil, nil
		}
	}
	return claims, nil
}

func encode(b []byte) string          { return base64.RawURLEncoding.EncodeToString(b) }
func decode(s string) ([]byte, error) { return base64.RawURLEncoding.DecodeString(s) }
