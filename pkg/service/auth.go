package service

import (
    "errors"
    "time"

    "github.com/golang-jwt/jwt/v5"
    "golang.org/x/crypto/bcrypt"

    "github.com/zhashkevych/todo-app"
    "github.com/zhashkevych/todo-app/pkg/repository"
)

type AuthConfig struct {
    SigningKey string
    TokenTTL   time.Duration
}

type tokenClaims struct {
    jwt.RegisteredClaims
    UserId int `json:"user_id"`
}

type AuthService struct {
    repo       repository.Authorization
    signingKey []byte
    tokenTTL   time.Duration
}

func NewAuthService(repo repository.Authorization, cfg AuthConfig) *AuthService {
    // Set reasonable defaults if not provided
    ttl := cfg.TokenTTL
    if ttl == 0 {
        ttl = 12 * time.Hour
    }
    return &AuthService{repo: repo, signingKey: []byte(cfg.SigningKey), tokenTTL: ttl}
}

func (s *AuthService) CreateUser(user todo.User) (int, error) {
    if user.Password == "" {
        return 0, errors.New("password is required")
    }
    hashed, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
    if err != nil {
        return 0, err
    }
    user.PasswordHash = string(hashed)
    user.Password = ""
    return s.repo.CreateUser(user)
}

func (s *AuthService) GenerateToken(username, password string) (string, error) {
    user, err := s.repo.GetUserByUsername(username)
    if err != nil {
        return "", err
    }

    if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
        return "", errors.New("invalid credentials")
    }

    now := time.Now()
    claims := &tokenClaims{
        RegisteredClaims: jwt.RegisteredClaims{
            ExpiresAt: jwt.NewNumericDate(now.Add(s.tokenTTL)),
            IssuedAt:  jwt.NewNumericDate(now),
        },
        UserId: user.Id,
    }

    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    return token.SignedString(s.signingKey)
}

func (s *AuthService) ParseToken(accessToken string) (int, error) {
    token, err := jwt.ParseWithClaims(accessToken, &tokenClaims{}, func(token *jwt.Token) (interface{}, error) {
        if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
            return nil, errors.New("invalid signing method")
        }
        return s.signingKey, nil
    })
    if err != nil {
        return 0, err
    }

    claims, ok := token.Claims.(*tokenClaims)
    if !ok || !token.Valid {
        return 0, errors.New("invalid token claims")
    }

    return claims.UserId, nil
}
