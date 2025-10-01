package user

import (
	"context"
	"errors"
	"golang-tweets/internal/dto"
	"golang-tweets/internal/model"
	"golang-tweets/pkg/jwt"
	"golang-tweets/pkg/refreshtoken"
	"net/http"
	"time"

	"golang.org/x/crypto/bcrypt"
)

func (s *userService) Login(ctx context.Context, req *dto.LoginRequest) (string, string, int, error) {
	//check if user is registered or not
	userExists, err := s.userRepo.GetUserByEmailOrUsername(ctx, req.Email, "")
	if err != nil {
		return "", "", http.StatusInternalServerError, err
	}

	if userExists == nil {
		return "", "", http.StatusNotFound, errors.New("wrong email or password")
	}

	// check if password is correct
	err = bcrypt.CompareHashAndPassword([]byte(userExists.Password), []byte(req.Password))
	if err != nil {
		return "", "", http.StatusNotFound, errors.New("wrong password")
	}

	//  generate access token
	token, err := jwt.CreateToken(userExists.ID, userExists.Username, s.cfg.SecretJwt)
	if err != nil {
		return "", "", http.StatusInternalServerError, err
	}

	//  generate refresh token
	now := time.Now()
	RefreshTokenExist, err := s.userRepo.GetRefreshToken(ctx, userExists.ID, now)
	if err != nil {
		return "", "", http.StatusInternalServerError, err
	}

	if RefreshTokenExist != nil {
		return token, RefreshTokenExist.RefreshToken, http.StatusOK, nil
	}

	refreshToken, err := refreshtoken.GenerateRefreshToken()
	if err != nil {
		return "", "", http.StatusInternalServerError, err
	}

	err = s.userRepo.StoreRefreshToken(ctx, &model.RefreshTokenModel{
		UserID:       userExists.ID,
		RefreshToken: refreshToken,
		CreatedAt:    now,
		UpdatedAt:    now,
		ExpiredAt:    time.Now().Add(7 * 24 * time.Hour),
	})
	if err != nil {
		return "", "", http.StatusInternalServerError, err
	}

	return token, refreshToken, http.StatusOK, nil

}
