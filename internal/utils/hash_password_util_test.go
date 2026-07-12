package utils

import (
	"strings"
	"testing"
)

func TestGeneratePassword(t *testing.T) {
	const length = 12

	password, err := GeneratePassword(length)
	if err != nil {
		t.Fatalf("GeneratePassword() error = %v", err)
	}
	if len(password) != length {
		t.Fatalf("GeneratePassword() length = %d, want %d", len(password), length)
	}

	const allowed = upperLetters + numbers
	for _, character := range password {
		if !strings.ContainsRune(allowed, character) {
			t.Fatalf("GeneratePassword() produced unsupported character %q", character)
		}
	}
}

func TestGeneratePasswordRejectsShortLength(t *testing.T) {
	if _, err := GeneratePassword(5); err == nil {
		t.Fatal("GeneratePassword() expected an error for a password shorter than six characters")
	}
}

func TestHashAndVerifyStoredPassword(t *testing.T) {
	const password = "Secure123"

	hash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("HashPassword() error = %v", err)
	}
	if hash == password {
		t.Fatal("HashPassword() returned the plaintext password")
	}

	matched, needsRehash := VerifyStoredPassword(password, hash)
	if !matched {
		t.Fatal("VerifyStoredPassword() did not match a valid bcrypt hash")
	}
	if needsRehash {
		t.Fatal("VerifyStoredPassword() requested rehash for a bcrypt hash")
	}

	matched, needsRehash = VerifyStoredPassword("Wrong123", hash)
	if matched || needsRehash {
		t.Fatal("VerifyStoredPassword() accepted an invalid password")
	}
}

func TestVerifyStoredPasswordSupportsLegacyMigration(t *testing.T) {
	const legacyPassword = "Legacy123"

	matched, needsRehash := VerifyStoredPassword(legacyPassword, legacyPassword)
	if !matched || !needsRehash {
		t.Fatalf("VerifyStoredPassword() = (%v, %v), want (true, true)", matched, needsRehash)
	}

	matched, needsRehash = VerifyStoredPassword("Wrong123", legacyPassword)
	if matched || needsRehash {
		t.Fatal("VerifyStoredPassword() accepted an invalid legacy password")
	}
}
