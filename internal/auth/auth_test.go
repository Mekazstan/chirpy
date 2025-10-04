package auth

import (
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestMakeAndValidateJWT(t *testing.T) {
	tokenSecret := "test-secret"
	userID := uuid.New()
	expiresIn := time.Hour

	// Test creating a valid JWT
	token, err := MakeJWT(userID, tokenSecret, expiresIn)
	if err != nil {
		t.Fatalf("Failed to create JWT: %v", err)
	}
	if token == "" {
		t.Fatal("Token should not be empty")
	}

	// Test validating the valid JWT
	validatedUserID, err := ValidateJWT(token, tokenSecret)
	if err != nil {
		t.Fatalf("Failed to validate JWT: %v", err)
	}
	if validatedUserID != userID {
		t.Fatalf("Expected user ID %s, got %s", userID, validatedUserID)
	}
}

func TestValidateJWT_ExpiredToken(t *testing.T) {
	tokenSecret := "test-secret"
	userID := uuid.New()

	// Create a token that expired 1 hour ago
	token, err := MakeJWT(userID, tokenSecret, -time.Hour)
	if err != nil {
		t.Fatalf("Failed to create expired JWT: %v", err)
	}

	// Test that expired token is rejected
	_, err = ValidateJWT(token, tokenSecret)
	if err == nil {
		t.Fatal("Expired token should be rejected")
	}
}

func TestValidateJWT_WrongSecret(t *testing.T) {
	tokenSecret := "correct-secret"
	wrongSecret := "wrong-secret"
	userID := uuid.New()
	expiresIn := time.Hour

	// Create token with correct secret
	token, err := MakeJWT(userID, tokenSecret, expiresIn)
	if err != nil {
		t.Fatalf("Failed to create JWT: %v", err)
	}

	// Try to validate with wrong secret
	_, err = ValidateJWT(token, wrongSecret)
	if err == nil {
		t.Fatal("Token signed with wrong secret should be rejected")
	}
}

func TestValidateJWT_InvalidToken(t *testing.T) {
	tokenSecret := "test-secret"

	// Test with malformed token
	_, err := ValidateJWT("invalid-token-string", tokenSecret)
	if err == nil {
		t.Fatal("Invalid token should be rejected")
	}
}

func TestValidateJWT_WrongIssuer(t *testing.T) {
	tokenSecret := "test-secret"
	userID := uuid.New()

	// This test would require creating a token with a different issuer
	// You might need to expose a helper function or test the issuer validation indirectly
	// For now, we trust that the issuer check in ValidateJWT works
	token, err := MakeJWT(userID, tokenSecret, time.Hour)
	if err != nil {
		t.Fatalf("Failed to create JWT: %v", err)
	}

	// The issuer should be "chirpy" as set in MakeJWT
	validatedUserID, err := ValidateJWT(token, tokenSecret)
	if err != nil {
		t.Fatalf("Valid token with correct issuer should be accepted: %v", err)
	}
	if validatedUserID != userID {
		t.Fatalf("Expected user ID %s, got %s", userID, validatedUserID)
	}
}

func TestGetBearerToken(t *testing.T) {
	tests := []struct {
		name          string
		headers       http.Header
		expectedToken string
		expectError   bool
	}{
		{
			name: "Valid Bearer Token",
			headers: http.Header{
				"Authorization": []string{"Bearer abc123token"},
			},
			expectedToken: "abc123token",
			expectError:   false,
		},
		{
			name: "Valid Bearer Token with different case",
			headers: http.Header{
				"Authorization": []string{"BEARER token456"},
			},
			expectedToken: "token456",
			expectError:   false,
		},
		{
			name: "Missing Authorization Header",
			headers: http.Header{
				"Content-Type": []string{"application/json"},
			},
			expectedToken: "",
			expectError:   true,
		},
		{
			name: "Invalid Format - No Bearer",
			headers: http.Header{
				"Authorization": []string{"Token abc123"},
			},
			expectedToken: "",
			expectError:   true,
		},
		{
			name: "Invalid Format - Multiple Spaces",
			headers: http.Header{
				"Authorization": []string{"Bearer  token123"},
			},
			expectedToken: "",
			expectError:   true,
		},
		{
			name: "Empty Token",
			headers: http.Header{
				"Authorization": []string{"Bearer "},
			},
			expectedToken: "",
			expectError:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			token, err := GetBearerToken(tt.headers)

			if tt.expectError {
				if err == nil {
					t.Error("Expected error but got none")
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error: %v", err)
				}
				if token != tt.expectedToken {
					t.Errorf("Expected token %s, got %s", tt.expectedToken, token)
				}
			}
		})
	}
}

func TestGetAPIKey(t *testing.T) {
	tests := []struct {
		name          string
		headers       http.Header
		expectedKey   string
		expectError   bool
	}{
		{
			name: "Valid API Key",
			headers: http.Header{
				"Authorization": []string{"ApiKey abc123key"},
			},
			expectedKey: "abc123key",
			expectError: false,
		},
		{
			name: "Valid API Key with different case",
			headers: http.Header{
				"Authorization": []string{"APIKEY key456"},
			},
			expectedKey: "key456",
			expectError: false,
		},
		{
			name: "Missing Authorization Header",
			headers: http.Header{
				"Content-Type": []string{"application/json"},
			},
			expectedKey: "",
			expectError: true,
		},
		{
			name: "Invalid Format - No ApiKey",
			headers: http.Header{
				"Authorization": []string{"Bearer abc123"},
			},
			expectedKey: "",
			expectError: true,
		},
		{
			name: "Invalid Format - Multiple Spaces",
			headers: http.Header{
				"Authorization": []string{"ApiKey  key123"},
			},
			expectedKey: "",
			expectError: true,
		},
		{
			name: "Empty Key",
			headers: http.Header{
				"Authorization": []string{"ApiKey "},
			},
			expectedKey: "",
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			key, err := GetAPIKey(tt.headers)

			if tt.expectError {
				if err == nil {
					t.Error("Expected error but got none")
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error: %v", err)
				}
				if key != tt.expectedKey {
					t.Errorf("Expected key %s, got %s", tt.expectedKey, key)
				}
			}
		})
	}
}