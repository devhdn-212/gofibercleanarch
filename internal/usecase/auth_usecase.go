package usecase

import (
	"errors"
	"time"

	"gofib3svelte/internal/entity"

	"github.com/golang-jwt/jwt/v5"
)

type AuthUsecase interface {
	Login(req entity.LoginRequest) (*entity.LoginResponse, error)
	RefreshToken(refreshToken string) (*entity.LoginResponse, error)
}

type authUsecase struct {
	jwtSecret string
}

func NewAuthUsecase(secret string) AuthUsecase {
	return &authUsecase{
		jwtSecret: secret,
	}
}

func (u *authUsecase) Login(req entity.LoginRequest) (*entity.LoginResponse, error) {
	// Validate credentials
	if req.Username != "admin" || req.Password != "admin" {
		return nil, errors.New("invalid credentials")
	}

	// Generate Access Token (10 mins)
	accessToken := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"username": req.Username,
		"exp":      time.Now().Add(10 * time.Minute).Unix(),
	})
	accessTokenString, err := accessToken.SignedString([]byte(u.jwtSecret))
	if err != nil {
		return nil, err
	}

	// Generate Refresh Token (1 day)
	refreshToken := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"username": req.Username,
		"exp":      time.Now().Add(24 * time.Hour).Unix(),
	})
	refreshTokenString, err := refreshToken.SignedString([]byte(u.jwtSecret))
	if err != nil {
		return nil, err
	}

	return &entity.LoginResponse{
		AccessToken:  accessTokenString,
		RefreshToken: refreshTokenString,
	}, nil
}

func (u *authUsecase) RefreshToken(refreshTokenStr string) (*entity.LoginResponse, error) {
	// Parse the token
	token, err := jwt.Parse(refreshTokenStr, func(token *jwt.Token) (interface{}, error) {
		return []byte(u.jwtSecret), nil
	})

	if err != nil || !token.Valid {
		return nil, errors.New("invalid refresh token")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, errors.New("invalid token claims")
	}

	// Check if it is expired (already done by Parse, but good to be explicit/safe)
	// exp := claims["exp"].(float64)
	// if int64(exp) < time.Now().Unix() {
	// 	return nil, errors.New("token expired")
	// }

	username, ok := claims["username"].(string)
	if !ok {
		return nil, errors.New("invalid username in token")
	}

	// In a real app, you should check if the user still exists in DB here.
	// We will skip that for this simple file-based/in-memory example as we don't have a user repo easily accessible here without injection.
	// But we know username is "admin"
	if username != "admin" {
		return nil, errors.New("unknown user")
	}

	// Generate NEW Access Token (10 mins)
	accessToken := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"username": username,
		"exp":      time.Now().Add(10 * time.Minute).Unix(),
	})
	newAccessTokenString, err := accessToken.SignedString([]byte(u.jwtSecret))
	if err != nil {
		return nil, err
	}

	// Generate NEW Refresh Token (1 day) - Rotating refresh tokens is safer
	newRefreshToken := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"username": username,
		"exp":      time.Now().Add(24 * time.Hour).Unix(),
	})
	newRefreshTokenString, err := newRefreshToken.SignedString([]byte(u.jwtSecret))
	if err != nil {
		return nil, err
	}

	return &entity.LoginResponse{
		AccessToken:  newAccessTokenString,
		RefreshToken: newRefreshTokenString,
	}, nil
}
