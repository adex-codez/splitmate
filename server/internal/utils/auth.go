package utils

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func GenerateAndHashRefreshToken() (rawToken string, hashedToken string, err error) {
	// Generate random token
	b := make([]byte, 32)
	_, err = rand.Read(b)
	if err != nil {
		return "", "", err
	}
	rawToken = base64.URLEncoding.EncodeToString(b)

	// Hash with SHA-256
	hash := sha256.Sum256([]byte(rawToken))
	hashedToken = base64.URLEncoding.EncodeToString(hash[:])

	return rawToken, hashedToken, nil
}

func GenerateJWT(username string, jwtSecret []byte, exiryDuration int64) (string, error) {
	claims := jwt.MapClaims{
		"username": username,
		"exp":      exiryDuration,
		"iat":      time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return token.SignedString(jwtSecret)
}

func ValidateJWT(tokenString string, jwtSecret []byte) (*jwt.Token, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		// Check the signing method
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method")
		}
		return jwtSecret, nil
	})

	if err != nil {
		return nil, err
	}

	if !token.Valid {
		return nil, fmt.Errorf("invalid token")
	}

	return token, nil
}
