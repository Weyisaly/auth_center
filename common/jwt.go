package utils

import (
	"errors"
	"fmt"
	"github.com/golang-jwt/jwt/v5"
	"math/rand"
	"os"
	"time"
)

func GenerateAdminTokens(phoneNumber, user_role string, store_id uint) (string, string, error) {
	secretKey := os.Getenv("enweyos")
	if secretKey == "" {
		secretKey = "enweyos" // Fallback for development
	}

	accessToken := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"phone_number": phoneNumber,
		"id":           store_id,
		"user_role":    user_role,
		"exp":          time.Now().Add(15 * time.Minute).Unix(),
	})
	access, err := accessToken.SignedString([]byte(secretKey))
	if err != nil {
		return "", "", err
	}

	refreshToken := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"phone_number": phoneNumber,
		"id":           store_id,
		"user_role":    user_role,
		"exp":          time.Now().Add(12 * time.Hour).Unix(),
	})
	refresh, err := refreshToken.SignedString([]byte(secretKey))
	if err != nil {
		return "", "", err
	}

	return access, refresh, nil
}

func ValidateAdminToken(tokenString string) (map[string]interface{}, error) {
	secretKey := os.Getenv("enweyos")
	if secretKey == "" {
		secretKey = "enweyos" // Fallback for development
	}

	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(secretKey), nil
	})

	if err != nil {
		return nil, fmt.Errorf("error parsing token: %v", err)
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		if exp, ok := claims["exp"].(float64); ok {
			if time.Unix(int64(exp), 0).Before(time.Now()) {
				return nil, errors.New("token has expired")
			}
		} else {
			return nil, errors.New("invalid or missing expiration claim")
		}

		return claims, nil
	}

	return nil, errors.New("invalid token")
}

func RefreshTokens(refreshTokenString string) (string, string, error) {
	secretKey := os.Getenv("enweyos")
	if secretKey == "" {
		secretKey = "enweyos"
	}

	refreshToken, err := jwt.Parse(refreshTokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(secretKey), nil
	})

	if err != nil || !refreshToken.Valid {
		return "", "", errors.New("invalid refresh token")
	}

	claims, ok := refreshToken.Claims.(jwt.MapClaims)
	if !ok {
		return "", "", errors.New("invalid claims in refresh token")
	}

	phoneNumber, ok := claims["phone_number"].(string)
	if !ok {
		return "", "", errors.New("phone number missing in token claims")
	}

	userID, ok := claims["id"].(float64)
	if !ok {
		return "", "", errors.New("user ID missing in token claims")
	}

	// Generate new tokens
	accessToken := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"phone_number": phoneNumber,
		"id":           uint(userID),
		"exp":          time.Now().Add(15 * time.Minute).Unix(),
	})
	access, err := accessToken.SignedString([]byte(secretKey))
	if err != nil {
		return "", "", err
	}

	newRefreshToken := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"phone_number": phoneNumber,
		"id":           uint(userID),
		"exp":          time.Now().Add(12 * time.Hour).Unix(),
	})
	refresh, err := newRefreshToken.SignedString([]byte(secretKey))
	if err != nil {
		return "", "", err
	}

	return access, refresh, nil
}

func GenerateUserTokens(phoneNumber string, userID uint) (string, string, error) {
	secretKey := os.Getenv("enweyos")
	if secretKey == "" {
		secretKey = "enweyos" // Fallback for development
	}

	accessToken := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"phone_number": phoneNumber,
		"id":           userID,
		"exp":          time.Now().Add(15 * time.Minute).Unix(),
	})
	access, err := accessToken.SignedString([]byte(secretKey))
	if err != nil {
		return "", "", err
	}

	refreshToken := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"phone_number": phoneNumber,
		"id":           userID,
		"exp":          time.Now().Add(12 * time.Hour).Unix(),
	})
	refresh, err := refreshToken.SignedString([]byte(secretKey))
	if err != nil {
		return "", "", err
	}

	return access, refresh, nil
}

func ValidateUserToken(tokenString string) (map[string]interface{}, error) {
	secretKey := os.Getenv("enweyos")
	if secretKey == "" {
		secretKey = "enweyos"
	}

	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(secretKey), nil
	})

	if err != nil {
		return nil, fmt.Errorf("error parsing token: %v", err)
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		if exp, ok := claims["exp"].(float64); ok {
			if time.Unix(int64(exp), 0).Before(time.Now()) {
				return nil, errors.New("token has expired")
			}
		} else {
			return nil, errors.New("invalid or missing expiration claim")
		}

		return claims, nil
	}

	return nil, errors.New("invalid token")
}

func GenerateOTP() string {
	rand.Seed(time.Now().UnixNano())
	return fmt.Sprintf("%05d", rand.Intn(100000))
}
