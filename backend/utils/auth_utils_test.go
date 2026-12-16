package utils

import (
	"testing"
	"time"

	jwtv5 "github.com/golang-jwt/jwt/v5"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func TestPasswordHashingAndVerification(t *testing.T) {
	hash, err := HashPassword("GymmySecure2026")
	if err != nil {
		t.Fatalf("HashPassword devolvió error inesperado: %v", err)
	}
	if hash == "" || hash == "GymmySecure2026" {
		t.Fatalf("hash inválido generado")
	}

	cases := []struct {
		name     string
		password string
		want     bool
	}{
		{"contraseña correcta", "GymmySecure2026", true},
		{"contraseña incorrecta", "OtraClave123", false},
		{"contraseña vacía", "", false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := CheckPasswordHash(tc.password, hash); got != tc.want {
				t.Fatalf("CheckPasswordHash(%q) = %v, quería %v", tc.password, got, tc.want)
			}
		})
	}
}

func TestJWTGenerationAndValidation(t *testing.T) {
	ConfigureJWT("unit_test_jwt_secret_key", 30*time.Minute)
	uid := primitive.NewObjectID()

	validToken, err := GenerateToken(uid, "mateo@gymmy.app", "client")
	if err != nil {
		t.Fatalf("GenerateToken falló: %v", err)
	}

	// Generar un token ya expirado firmando con la misma clave
	expiredClaims := Claims{
		UserID: uid.Hex(),
		Email:  "mateo@gymmy.app",
		Role:   "client",
		RegisteredClaims: jwtv5.RegisteredClaims{
			ExpiresAt: jwtv5.NewNumericDate(time.Now().Add(-5 * time.Minute)),
			IssuedAt:  jwtv5.NewNumericDate(time.Now().Add(-1 * time.Hour)),
		},
	}
	expiredToken, _ := jwtv5.NewWithClaims(jwtv5.SigningMethodHS256, expiredClaims).SignedString([]byte("unit_test_jwt_secret_key"))

	// Generar un token firmado con otro secreto
	wrongSecretToken, _ := jwtv5.NewWithClaims(jwtv5.SigningMethodHS256, Claims{
		UserID: uid.Hex(),
		Email:  "hacker@test.com",
		Role:   "admin",
		RegisteredClaims: jwtv5.RegisteredClaims{
			ExpiresAt: jwtv5.NewNumericDate(time.Now().Add(1 * time.Hour)),
		},
	}).SignedString([]byte("otro_secreto_distinto"))

	cases := []struct {
		name      string
		token     string
		wantError bool
		wantRole  string
	}{
		{"token válido", validToken, false, "client"},
		{"token expirado", expiredToken, true, ""},
		{"token firmado con otro secreto", wrongSecretToken, true, ""},
		{"token malformado", "no.es.un.jwt", true, ""},
		{"token vacío", "", true, ""},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			claims, err := ValidateToken(tc.token)
			if tc.wantError && err == nil {
				t.Fatalf("esperaba error para %s, pero validó OK", tc.name)
			}
			if !tc.wantError {
				if err != nil {
					t.Fatalf("error inesperado: %v", err)
				}
				if claims.UserID != uid.Hex() || claims.Role != tc.wantRole {
					t.Fatalf("claims inesperados: %+v", claims)
				}
			}
		})
	}
}

func TestObjectIDHelpers(t *testing.T) {
	orig := primitive.NewObjectID()
	hex := GetStringIDFromObjectID(orig)

	parsed, err := GetObjectIDFromStringID(hex)
	if err != nil || parsed != orig {
		t.Fatalf("conversión ida/vuelta ObjectID falló: got=%v err=%v", parsed, err)
	}

	if _, err := GetObjectIDFromStringID("id-invalido"); err == nil {
		t.Fatalf("esperaba error para ObjectID hexadecimal inválido")
	}
}
