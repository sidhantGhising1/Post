package post

import (
	"context"
	"errors"
	"golang-tweets/internal/dto"
	"golang-tweets/internal/model"
	"net/http"
	"time"
)

func (s *postService) UpdatePost(ctx context.Context, req *dto.CreateOrUpdatePostRequest, postID, userID int64) (int, error) {
	// check whether this postID exists
	postExists, err := s.postRepo.GetPostById(ctx, postID)
	if err != nil {
		return http.StatusInternalServerError, err
	}

	if postExists == nil {
		return http.StatusNotFound, errors.New("tweet not found")
	}

	if postExists.UserID != userID {
		return http.StatusNotFound, errors.New("tweet not found")
	}

	// update post
	err = s.postRepo.UpdatePost(ctx, &model.PostModel{
		Title:     req.Title,
		Content:   req.Content,
		UpdatedAt: time.Now(),
	}, postID)
	if err != nil {
		return http.StatusInternalServerError, err
	}

	return http.StatusOK, nil
}
