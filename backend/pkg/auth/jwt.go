package auth

import (
    "errors"
    "time"

    "github.com/golang-jwt/jwt/v5"
    "staffing-system/internal/config"
)

// Claims 自定义 JWT 声明结构体
type Claims struct {
    UserID   int    `json:"user_id"`
    Username string `json:"username"`
    RealName string `json:"real_name"`
    Role     string `json:"role"`
    jwt.RegisteredClaims
}

// GenerateToken 生成 JWT Token
func GenerateToken(userID int, username, realName, role string) (string, error) {
    claims := Claims{
        UserID:   userID,
        Username: username,
        RealName: realName,
        Role:     role,
        RegisteredClaims: jwt.RegisteredClaims{
            ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Duration(config.AppConfig.JWTExpireHours) * time.Hour)),
            IssuedAt:  jwt.NewNumericDate(time.Now()),
            Issuer:    "staffing-system",
        },
    }

    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    return token.SignedString([]byte(config.AppConfig.JWTSecret))
}

// VerifyToken 验证 JWT Token
func VerifyToken(tokenString string) (*Claims, error) {
    token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
        return []byte(config.AppConfig.JWTSecret), nil
    })

    if err != nil {
        return nil, err
    }

    if claims, ok := token.Claims.(*Claims); ok && token.Valid {
        return claims, nil
    }

    return nil, errors.New("invalid token")
}