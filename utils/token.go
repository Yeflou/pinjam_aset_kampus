package utils

import (
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func GenerateToken(user_id uint, role string) (string, error) {
	// 1. Ambil secret key dari .env, fallback ke default jika tidak ada
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		secret = "your-super-secret-jwt-key-change-this-in-production" // Default untuk development
	}

	// 2. Tentukan isi token (Claims)
	claims := jwt.MapClaims{
		"user_id": user_id,
		"role":    role,
		"exp":     time.Now().Add(time.Hour * 24 * 7).Unix(), // Token berlaku 7 hari
	}

	// 3. Buat token
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// 4. Tanda tangani token dengan secret key
	return token.SignedString([]byte(secret))
}