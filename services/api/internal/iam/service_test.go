package iam

import "testing"

func TestNewToken(t *testing.T) {
	raw, hash, err := newToken()
	if err != nil {
		t.Fatalf("expected token generation, got error: %v", err)
	}
	if raw == "" || hash == "" {
		t.Fatalf("expected non-empty token and hash")
	}
	if raw == hash {
		t.Fatalf("raw token and hash should differ")
	}
}
