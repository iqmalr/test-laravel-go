package jwt_test

import (
	"testing"
	"time"

	"app/support/jwt"
)

func TestTokensRoundTripAndRejectTampering(t *testing.T) {
	now := time.Now()
	token, err := jwt.Sign("s3cret", jwt.Claims{Sub: 7, Exp: now.Add(time.Hour).Unix()})
	if err != nil {
		t.Fatal(err)
	}

	claims, err := jwt.Verify("s3cret", token, now)
	if err != nil || claims.Sub != 7 {
		t.Fatalf("claims = %+v, err = %v", claims, err)
	}

	if _, err := jwt.Verify("other", token, now); err == nil {
		t.Fatal("wrong secret accepted")
	}

	if _, err := jwt.Verify("s3cret", token, now.Add(2*time.Hour)); err == nil {
		t.Fatal("expired token accepted")
	}
}

func TestAcceptsTokenIssuedByPHP(t *testing.T) {
	// {"sub":"7","exp":4102444800} signed with "s3cret". PHP and Rust write the header as {"typ":"JWT","alg":"HS256"}, key order differs from Go.
	const token = "eyJ0eXAiOiJKV1QiLCJhbGciOiJIUzI1NiJ9.eyJzdWIiOiI3IiwiZXhwIjo0MTAyNDQ0ODAwfQ.v7HUn7rAsdJ21yIYy6_d66RckPXcU9kmKEZpiToSthw"

	claims, err := jwt.Verify("s3cret", token, time.Now())
	if err != nil || claims.Sub != 7 {
		t.Fatalf("claims = %+v, err = %v", claims, err)
	}
}
