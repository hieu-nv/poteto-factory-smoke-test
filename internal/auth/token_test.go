package auth

import (
	"errors"
	"testing"
)

func TestParseBearerToken(t *testing.T) {
	token, err := ParseBearerToken("Bearer secret-123")
	if err != nil || token != "secret-123" {
		t.Fatalf("ParseBearerToken valid = (%q, %v)", token, err)
	}
	token, err = ParseBearerToken("  bearer   abc.def  ")
	if err != nil || token != "abc.def" {
		t.Fatalf("ParseBearerToken case-insensitive = (%q, %v)", token, err)
	}

	if _, err := ParseBearerToken("   "); !errors.Is(err, ErrMissingBearerToken) {
		t.Fatalf("empty header err = %v, want ErrMissingBearerToken", err)
	}

	for _, bad := range []string{"Basic abc", "Bearer", "Bearer   ", "Bearer two words"} {
		if _, err := ParseBearerToken(bad); !errors.Is(err, ErrInvalidBearerToken) {
			t.Fatalf("ParseBearerToken(%q) err = %v, want ErrInvalidBearerToken", bad, err)
		}
	}
}

func TestVerifyToken(t *testing.T) {
	if !VerifyToken("tok-1", "tok-1") {
		t.Fatal("expected matching tokens to verify")
	}
	if VerifyToken("tok-1", "tok-2") {
		t.Fatal("expected mismatched tokens to fail")
	}
	if VerifyToken("", "") || VerifyToken("tok-1", "") || VerifyToken("", "tok-1") {
		t.Fatal("expected empty provided or expected token to fail")
	}
}
