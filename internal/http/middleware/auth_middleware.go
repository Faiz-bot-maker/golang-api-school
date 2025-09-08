package middleware

import (
	"context"
	"net/http"
	"strings"
)

// ContextKey untuk menyimpan data user di context
type ContextKey string

const UserContextKey ContextKey = "user"

// AuthMiddleware sederhana: cek Authorization Bearer token
func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			http.Error(w, "Unauthorized: missing token", http.StatusUnauthorized)
			return
		}

		// Contoh: format header harus "Bearer <token>"
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			http.Error(w, "Unauthorized: invalid token format", http.StatusUnauthorized)
			return
		}

		token := parts[1]

		// ⚠️ Di sini kamu bisa tambahkan validasi token JWT / static token
		// Contoh sederhana (hardcoded):
		if token != "my-secret-token" {
			http.Error(w, "Unauthorized: invalid token", http.StatusUnauthorized)
			return
		}

		// Simpan informasi user ke context
		ctx := context.WithValue(r.Context(), UserContextKey, "student")
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
