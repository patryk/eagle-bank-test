package internal

import (
	"testing"
)

func TestHashPassword(t *testing.T) {
	password := "supersecret"
	hash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("HashPassword failed: %v", err)
	}
	if hash == "" {
		t.Fatal("HashPassword returned empty string")
	}
	if hash == password {
		t.Fatal("HashPassword returned plaintext")
	}
	if !CheckPasswordHash(password, hash) {
		t.Fatal("CheckPasswordHash returned false for correct password")
	}
	if CheckPasswordHash("wrong", hash) {
		t.Fatal("CheckPasswordHash returned true for wrong password")
	}
}

func TestGenerateAndValidateToken(t *testing.T) {
	InitAuth("test-secret-key-for-unit-tests")

	t.Run("valid token", func(t *testing.T) {
		token, err := GenerateToken("usr-test123")
		if err != nil {
			t.Fatalf("GenerateToken failed: %v", err)
		}
		userID, err := ValidateToken(token)
		if err != nil {
			t.Fatalf("ValidateToken failed: %v", err)
		}
		if userID != "usr-test123" {
			t.Errorf("userID = %q, want usr-test123", userID)
		}
	})

	t.Run("invalid token", func(t *testing.T) {
		_, err := ValidateToken("totally.invalid.token")
		if err == nil {
			t.Fatal("expected error for invalid token")
		}
	})

	t.Run("empty token", func(t *testing.T) {
		_, err := ValidateToken("")
		if err == nil {
			t.Fatal("expected error for empty token")
		}
	})
}
