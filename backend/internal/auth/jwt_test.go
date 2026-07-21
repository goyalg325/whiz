package auth

import (
	"strings"
	"testing"
	"time"
)

func TestTokenManagerIssueAndVerify(t *testing.T) {
	manager := NewTokenManager("test-secret", time.Hour)
	token, claims, err := manager.Issue("user-1", "mohit@example.com", "Mohit")
	if err != nil {
		t.Fatalf("Issue returned error: %v", err)
	}
	if claims.Subject != "user-1" {
		t.Fatalf("unexpected subject: %s", claims.Subject)
	}

	verified, err := manager.Verify(token)
	if err != nil {
		t.Fatalf("Verify returned error: %v", err)
	}
	if verified.Email != "mohit@example.com" {
		t.Fatalf("unexpected email: %s", verified.Email)
	}
}

func TestTokenManagerRejectsTamperedToken(t *testing.T) {
	manager := NewTokenManager("test-secret", time.Hour)
	token, _, err := manager.Issue("user-1", "mohit@example.com", "Mohit")
	if err != nil {
		t.Fatalf("Issue returned error: %v", err)
	}

	tampered := token[:len(token)-2] + "xx"
	if _, err := manager.Verify(tampered); err == nil {
		t.Fatal("expected tampered token to fail")
	}
}

func TestTokenFromBearer(t *testing.T) {
	token, err := TokenFromBearer("Bearer abc.def.ghi")
	if err != nil {
		t.Fatalf("TokenFromBearer returned error: %v", err)
	}
	if token != "abc.def.ghi" {
		t.Fatalf("unexpected token: %s", token)
	}
	if _, err := TokenFromBearer("Basic abc"); err == nil || !strings.Contains(err.Error(), "Bearer") {
		t.Fatal("expected bearer validation error")
	}
}
