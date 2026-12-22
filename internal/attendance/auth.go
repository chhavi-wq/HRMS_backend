
package attendance

import (
    "net/http"
    "os"
    "strings"

    "github.com/gin-gonic/gin"
    "github.com/golang-jwt/jwt/v5"
    "github.com/google/uuid"
)

func AuthMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        authHeader := c.GetHeader("Authorization")

        if authHeader == "" {
            c.JSON(http.StatusUnauthorized, gin.H{
                "message": "Authorization token is required",
            })
            c.Abort()
            return
        }

        tokenParts := strings.SplitN(authHeader, " ", 2)

        if len(tokenParts) != 2 || tokenParts[0] != "Bearer" {
            c.JSON(http.StatusUnauthorized, gin.H{
                "message": "Invalid authorization format",
            })
            c.Abort()
            return
        }

        secret := os.Getenv("JWT_SECRET")
        if secret == "" {
            c.JSON(http.StatusInternalServerError, gin.H{
                "message": "JWT secret is not configured",
            })
            c.Abort()
            return
        }

        claims := &Claims{}

        token, err := jwt.ParseWithClaims(
            tokenParts[1],
            claims,
            func(token *jwt.Token) (interface{}, error) {
                if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
                    return nil, jwt.ErrSignatureInvalid
                }
                return []byte(secret), nil
            },
        )

        if err != nil || !token.Valid {
            c.JSON(http.StatusUnauthorized, gin.H{
                "message": "Invalid or expired token",
            })
            c.Abort()
            return
        }

        if claims.EmployeeID == uuid.Nil {
            c.JSON(http.StatusUnauthorized, gin.H{
                "message": "Employee ID missing from token",
            })
            c.Abort()
            return
        }

        c.Set("claims", claims)
        c.Next()
    }
}
