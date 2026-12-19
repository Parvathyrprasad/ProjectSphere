package jwt

import (
	"testing"
	"time"

	jwtlib "github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

const testSecret = "project-sphere-test-secret-for-unit-tests"

func TestGenerateAndParseTenantToken(t *testing.T) {
	userID := uuid.NewString()
	tenantID := uuid.NewString()

	signedToken, err := Generate(
		userID,
		OrgAdmin,
		tenantID,
		testSecret,
		24*time.Hour,
	)
	if err != nil {
		t.Fatalf("Generate() failed: %v", err)
	}

	claims, err := Parse(signedToken, testSecret)
	if err != nil {
		t.Fatalf("Parse() failed: %v", err)
	}

	if claims.UserID != userID {
		t.Errorf("expected user ID %s, got %s", userID, claims.UserID)
	}

	if claims.TenantID != tenantID {
		t.Errorf("expected tenant ID %s, got %s", tenantID, claims.TenantID)
	}

	if claims.Role != OrgAdmin {
		t.Errorf("expected role %s, got %s", OrgAdmin, claims.Role)
	}
}

func TestGenerateSuperAdminToken(t *testing.T) {
	userID := uuid.NewString()

	signedToken, err := Generate(
		userID,
		SuperAdmin,
		"",
		testSecret,
		24*time.Hour,
	)
	if err != nil {
		t.Fatalf("Generate() failed: %v", err)
	}

	claims, err := Parse(signedToken, testSecret)
	if err != nil {
		t.Fatalf("Parse() failed: %v", err)
	}

	if claims.TenantID != "" {
		t.Errorf("expected empty tenant ID, got %s", claims.TenantID)
	}
}

func TestParseRejectsWrongSecret(t *testing.T) {
	token, err := Generate(
		uuid.NewString(),
		OrgAdmin,
		uuid.NewString(),
		testSecret,
		24*time.Hour,
	)
	if err != nil {
		t.Fatalf("Generate() failed: %v", err)
	}

	_, err = Parse(token, "incorrect-secret")
	if err == nil {
		t.Fatal("expected token with incorrect secret to be rejected")
	}
}

func TestParseRejectsExpiredToken(t *testing.T) {
	userID := uuid.NewString()

	claims := Claims{
		UserID:   userID,
		Role:     SuperAdmin,
		TenantID: "",
		RegisteredClaims: jwtlib.RegisteredClaims{
			Issuer:    Issuer,
			Subject:   userID,
			IssuedAt:  jwtlib.NewNumericDate(time.Now().Add(-2 * time.Hour)),
			ExpiresAt: jwtlib.NewNumericDate(time.Now().Add(-1 * time.Hour)),
		},
	}

	token := jwtlib.NewWithClaims(jwtlib.SigningMethodHS256, claims)

	signedToken, err := token.SignedString([]byte(testSecret))
	if err != nil {
		t.Fatalf("signing expired token: %v", err)
	}

	_, err = Parse(signedToken, testSecret)
	if err == nil {
		t.Fatal("expected expired token to be rejected")
	}
}

func TestGenerateRejectsTenantUserWithoutTenant(t *testing.T) {
	_, err := Generate(
		uuid.NewString(),
		OrgAdmin,
		"",
		testSecret,
		24*time.Hour,
	)

	if err == nil {
		t.Fatal("expected missing tenant ID to be rejected")
	}
}
