package jwt

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json/v2"
	"errors"
	"strings"
	"time"
)

var ErrInvalid = errors.New("jwt: invalid token")

type Claims struct {
	// sub is a JSON string, as in RFC 7519 and the PHP and Rust stacks.
	Sub int64 `json:"sub,string"`
	Exp int64 `json:"exp"`
}

const header = `{"alg":"HS256","typ":"JWT"}`

var enc = base64.RawURLEncoding

func Sign(secret string, claims Claims) (string, error) {
	payload, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}

	signing := enc.EncodeToString([]byte(header)) + "." + enc.EncodeToString(payload)

	return signing + "." + enc.EncodeToString(mac(secret, signing)), nil
}

func Verify(secret, token string, now time.Time) (Claims, error) {
	signing, sig, ok := cutLast(token, ".")
	if !ok {
		return Claims{}, ErrInvalid
	}

	got, err := enc.DecodeString(sig)
	if err != nil || !hmac.Equal(got, mac(secret, signing)) {
		return Claims{}, ErrInvalid
	}

	head, body, _ := strings.Cut(signing, ".")
	headJSON, err := enc.DecodeString(head)
	var h struct {
		Alg string `json:"alg"`
	}
	if err != nil || json.Unmarshal(headJSON, &h) != nil || h.Alg != "HS256" {
		return Claims{}, ErrInvalid
	}

	payload, err := enc.DecodeString(body)
	if err != nil {
		return Claims{}, ErrInvalid
	}

	var claims Claims
	if err := json.Unmarshal(payload, &claims); err != nil || claims.Exp <= now.Unix() {
		return Claims{}, ErrInvalid
	}

	return claims, nil
}

func mac(secret, signing string) []byte {
	h := hmac.New(sha256.New, []byte(secret))
	h.Write([]byte(signing))

	return h.Sum(nil)
}

func cutLast(s, sep string) (before, after string, ok bool) {
	i := strings.LastIndex(s, sep)
	if i < 0 {
		return s, "", false
	}

	return s[:i], s[i+len(sep):], true
}
