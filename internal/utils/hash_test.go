package utils

import "testing"

func TestHashAndCheckPassword(t *testing.T) {
	hash, err := HashPassword("s3cret-password")
	if err != nil {
		t.Fatalf("HashPassword returned error: %v", err)
	}

	if !CheckPassword(hash, "s3cret-password") {
		t.Error("expected correct password to match hash")
	}

	if CheckPassword(hash, "wrong-password") {
		t.Error("expected incorrect password to not match hash")
	}
}
