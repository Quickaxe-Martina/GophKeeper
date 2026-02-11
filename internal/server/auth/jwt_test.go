package auth

import (
	"testing"
	"time"
)

func TestBuildAndParseJWT(t *testing.T) {
	secretKey := "test-secret-key"
	userID := 123
	tokenExp := time.Hour

	token, err := BuildJWTString(secretKey, tokenExp, userID)
	if err != nil {
		t.Errorf("BuildJWTString failed: %v", err)
	}

	parsedUserID := GetUserID(token, secretKey)
	if parsedUserID != userID {
		t.Errorf("Expected userID %d, got %d", userID, parsedUserID)
	}
}

func TestGetUserID_InvalidToken(t *testing.T) {
	secretKey := "test-secret-key"
	invalidToken := "invalid.token.here"

	userID := GetUserID(invalidToken, secretKey)
	if userID != -1 {
		t.Errorf("Expected -1 for invalid token, got %d", userID)
	}
}

func TestGetUserID_WrongSecret(t *testing.T) {
	secretKey := "test-secret-key"
	wrongSecret := "wrong-secret"
	userID := 123
	tokenExp := time.Hour

	token, _ := BuildJWTString(secretKey, tokenExp, userID)
	parsedUserID := GetUserID(token, wrongSecret)

	if parsedUserID != -1 {
		t.Errorf("Expected -1 for wrong secret, got %d", parsedUserID)
	}
}
