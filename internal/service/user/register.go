package user

import (
	"context"
	"errors"
	"golang-tweets/internal/dto"
	"golang-tweets/internal/model"
	"net/http"
	"time"

	"golang.org/x/crypto/bcrypt"
)

func (s *userService) Register(ctx context.Context, req *dto.RegisterRequest) (int64, int, error) {
	// check user already exists
	userExist, err := s.userRepo.GetUserByEmailOrUsername(ctx, req.Email, req.Password)
	if err != nil {
		return 0, http.StatusInternalServerError, err
	}

	if userExist != nil {
		return 0, http.StatusBadRequest, errors.New("user already exists")
	}

	// hash password
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return 0, http.StatusInternalServerError, err
	}

	//create user
	now := time.Now()
	userModel := &model.UserModel{
		Email:     req.Email,
		Username:  req.Username,
		Password:  string(passwordHash),
		CreatedAt: now,
		UpdateAt:  now,
	}

	userID, err := s.userRepo.CreateUser(ctx, userModel)
	if err != nil {
		return 0, http.StatusInternalServerError, err
	}

	return userID, http.StatusCreated, nil
}
