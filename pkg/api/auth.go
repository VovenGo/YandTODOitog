package api

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"os"

	"github.com/golang-jwt/jwt/v5"
)

const tokenCookieName = "token"

type authClaims struct {
	PasswordHash string `json:"password_hash"`
	jwt.RegisteredClaims
}

func auth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		password := os.Getenv("TODO_PASSWORD")
		if password == "" {
			next(w, r)
			return
		}

		cookie, err := r.Cookie(tokenCookieName)
		if err != nil || !validToken(cookie.Value, password) {
			http.Error(w, "Нужна авторизация", http.StatusUnauthorized)
			return
		}

		next(w, r)
	}
}

func makeToken(password string) (string, error) {
	claims := authClaims{
		PasswordHash: hashPassword(password),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(tokenSecret(password))
}

func validToken(tokenString string, password string) bool {
	if tokenString == "" {
		return false
	}

	claims := &authClaims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (any, error) {
		return tokenSecret(password), nil
	})
	if err != nil || !token.Valid {
		return false
	}

	return claims.PasswordHash == hashPassword(password)
}

func hashPassword(password string) string {
	sum := sha256.Sum256([]byte(password))
	return hex.EncodeToString(sum[:])
}

func tokenSecret(password string) []byte {
	sum := sha256.Sum256([]byte("todo-secret:" + password))
	return sum[:]
}
