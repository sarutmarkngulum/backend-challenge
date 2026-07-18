package middleware

import (
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"backend-challenge/internal/core/apperrors"

	"github.com/golang-jwt/jwt/v5"
)

func GenerateAccessToken(userID string) (string, error) {
	claims := jwt.MapClaims{
		"sub": userID,
		"exp": time.Now().Add(jwtAccessTokenTTL()).Unix(),
		"iat": time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(jwtSecret())
}

func JWTAuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			writeUnauthorized(w, apperrors.ErrAuthorizationHeaderRequired)
			return
		}

		tokenString, ok := strings.CutPrefix(authHeader, "Bearer ")
		if !ok || strings.TrimSpace(tokenString) == "" {
			writeUnauthorized(w, apperrors.ErrBearerTokenRequired)
			return
		}

		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (any, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, jwt.ErrTokenSignatureInvalid
			}

			return jwtSecret(), nil
		})
		if err != nil || !token.Valid {
			writeUnauthorized(w, apperrors.ErrInvalidOrExpiredToken)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func jwtSecret() []byte {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		secret = "dev-secret"
	}

	return []byte(secret)
}

func jwtAccessTokenTTL() time.Duration {
	hoursValue := os.Getenv("JWT_ACCESS_TOKEN_EXPIRES_HOURS")
	if hoursValue == "" {
		return 24 * time.Hour
	}

	hours, err := strconv.Atoi(hoursValue)
	if err != nil || hours <= 0 {
		log.Printf("Invalid JWT_ACCESS_TOKEN_EXPIRES_HOURS=%q, using default 24h", hoursValue)
		return 24 * time.Hour
	}

	return time.Duration(hours) * time.Hour
}

func writeUnauthorized(w http.ResponseWriter, err error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusUnauthorized)
	_, _ = w.Write([]byte(`{"success":false,"message":"Unauthorized","error":{"message":"` + err.Error() + `"}}`))
}
