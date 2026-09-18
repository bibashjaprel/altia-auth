package utils

import (
	"testing"
	"time"
)

func TestGenerateAndParseAccessToken(t *testing.T) {
	secret := "test-secret"
	roleID := int64(2)

	token, err := GenerateAccessToken(secret, time.Minute, 42, "user@example.com", &roleID)
	if err != nil {
		t.Fatalf("GenerateAccessToken returned error: %v", err)
	}

	claims, err := ParseAccessToken(secret, token)
	if err != nil {
		t.Fatalf("ParseAccessToken returned error: %v", err)
	}

	if claims.UserID != 42 {
		t.Errorf("expected UserID 42, got %d", claims.UserID)
	}
	if claims.Email != "user@example.com" {
		t.Errorf("expected email user@example.com, got %s", claims.Email)
	}
	if claims.RoleID == nil || *claims.RoleID != 2 {
		t.Errorf("expected RoleID 2, got %v", claims.RoleID)
	}
}

func TestParseAccessTokenExpired(t *testing.T) {
	secret := "test-secret"

	token, err := GenerateAccessToken(secret, -time.Minute, 1, "user@example.com", nil)
	if err != nil {
		t.Fatalf("GenerateAccessToken returned error: %v", err)
	}

	if _, err := ParseAccessToken(secret, token); err == nil {
		t.Error("expected expired token to fail parsing")
	}
}

func TestParseAccessTokenWrongSecret(t *testing.T) {
	token, err := GenerateAccessToken("secret-a", time.Minute, 1, "user@example.com", nil)
	if err != nil {
		t.Fatalf("GenerateAccessToken returned error: %v", err)
	}

	if _, err := ParseAccessToken("secret-b", token); err == nil {
		t.Error("expected token signed with a different secret to fail parsing")
	}
}
