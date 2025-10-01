package comment

import (
	"context"
	"errors"
	"golang-tweets/internal/dto"
	"golang-tweets/internal/model"
	"net/http"
	"time"
)

func (s *commentService) CreateComment(ctx context.Context, req *dto.StoreCommentRequest, userID int64) (int, error) {
	postExists, err := s.postRepo.GetPostById(ctx, req.PostID)
	if err != nil {
		return http.StatusInternalServerError, err
	}

	if postExists == nil {
		return http.StatusNotFound, errors.New("post not found")
	}

	// create/ store in db
	err = s.commentRepo.StoreComment(ctx, &model.CommentModel{
		PostID:    postExists.ID,
		UserID:    userID,
		Content:   req.Content,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	})
	if err != nil {
		return http.StatusInternalServerError, err
	}

	return http.StatusCreated, nil
}
