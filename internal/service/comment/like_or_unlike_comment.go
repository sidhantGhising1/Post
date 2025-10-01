package comment

import (
	"context"
	"errors"
	"golang-tweets/internal/model"
	"net/http"
	"time"
)

func (s *commentService) LikeOrUnlikeComment(ctx context.Context, commentID, userID int64) (int, error) {

	commentExists, err := s.commentRepo.GetCommentById(ctx, commentID)
	if err != nil {
		return http.StatusInternalServerError, err
	}

	if commentExists == nil {
		return http.StatusNotFound, errors.New("comment not found")
	}

	userLikedComment, err := s.commentRepo.IsUserAlreadyLikeComment(ctx, commentID, userID)
	if err != nil {
		return http.StatusInternalServerError, err
	}

	if userLikedComment {
		err := s.commentRepo.DeleteLikeComment(ctx, commentID, userID)
		if err != nil {
			return http.StatusInternalServerError, err
		}
	} else {
		err := s.commentRepo.StoreLikeComment(ctx, &model.CommentLikeModel{
			CommentID: commentID,
			UserID:    userID,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		})
		if err != nil {
			return http.StatusInternalServerError, err
		}
	}

	return http.StatusOK, nil
}
