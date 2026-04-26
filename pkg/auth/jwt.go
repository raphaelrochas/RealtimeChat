package auth

import (
	"fmt"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type Claims struct {
	UserID   string `json:"user_id"`
	Username string `json:"username"`
	RoomID   string `json:"room_id"`
	jwt.RegisteredClaims
}

var key = []byte(os.Getenv("JWT"))

func TokenGenerator(userID uuid.UUID, username string, roomID string) (string, error) {
	claims := Claims{
		UserID:   userID.String(),
		Username: username,
		RoomID:   roomID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(key)
}

func TokenValidator(tokenStr string) (*jwt.Token, error) {
	return jwt.ParseWithClaims(tokenStr, &Claims{}, func(token *jwt.Token) (any, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("wrong signing method %s", token.Header["alg"])
		}
		return key, nil
	})
}

func UserDataExtractor(c *gin.Context) (string, string, string, error) {
	tokenStr := c.Query("token")
	if tokenStr == "" {
		return "", "", "", fmt.Errorf("no token provided")
	}

	token, err := TokenValidator(tokenStr)
	if err != nil || !token.Valid {
		return "", "", "", fmt.Errorf("token invalid: %v", err)
	}

	claims, ok := token.Claims.(*Claims)

	if !ok || !token.Valid {
		return "", "", "", fmt.Errorf("could not extract claims")
	}

	return claims.UserID, claims.Username, claims.RoomID, nil
}
