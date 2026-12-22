
package main

import (
    "fmt"
    "os"
    "time"

    "github.com/golang-jwt/jwt/v5"
    "github.com/joho/godotenv"
)

func main() {
    _ = godotenv.Load("../.env")

    secret := os.Getenv("JWT_SECRET")
    if secret == "" {
        panic("JWT_SECRET is missing")
    }

    claims := jwt.MapClaims{
        "employee_id": "e9350496-9322-47b2-8f84-a2188cce336d",
        "exp":         time.Now().Add(24 * time.Hour).Unix(),
    }

    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

    signedToken, err := token.SignedString([]byte(secret))
    if err != nil {
        panic(err)
    }

    fmt.Println(signedToken)
}
