package auth

import (
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"strings"
	"time"
)

type Claims struct {
	UserID uint `json:"userID"`
	jwt.RegisteredClaims
}

func Issue(id uint, secret string) (string, error) {
	now := time.Now()
	return jwt.NewWithClaims(jwt.SigningMethodHS256, Claims{UserID: id, RegisteredClaims: jwt.RegisteredClaims{IssuedAt: jwt.NewNumericDate(now), ExpiresAt: jwt.NewNumericDate(now.Add(24 * time.Hour))}}).SignedString([]byte(secret))
}
func Middleware(secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		raw, ok := strings.CutPrefix(c.GetHeader("Authorization"), "Bearer ")
		if !ok || raw == "" {
			c.AbortWithStatusJSON(401, gin.H{"error": "Unauthorized access"})
			return
		}
		claims := &Claims{}
		token, e := jwt.ParseWithClaims(raw, claims, func(t *jwt.Token) (interface{}, error) { return []byte(secret), nil }, jwt.WithValidMethods([]string{"HS256"}), jwt.WithExpirationRequired())
		if e != nil || !token.Valid || claims.UserID == 0 {
			c.AbortWithStatusJSON(401, gin.H{"error": "Unauthorized access"})
			return
		}
		c.Set("userID", claims.UserID)
		c.Next()
	}
}
