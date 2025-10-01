package comment

import (
	"context"
	"golang-tweets/internal/config"
	"golang-tweets/internal/dto"
	"golang-tweets/internal/repository/comment"
	"golang-tweets/internal/repository/post"
)

type CommentService interface {
	CreateComment(ctx context.Context, req *dto.StoreCommentRequest, userID int64) (int, error)
	LikeOrUnlikeComment(ctx context.Context, commentID, userID int64) (int, error)
}

type commentService struct {
	cfg         *config.Config
	commentRepo comment.CommentRepository
	postRepo    post.PostRepository
}

func NewCommentService(cfg *config.Config, commentRepo comment.CommentRepository, postRepo post.PostRepository) CommentService {
	return &commentService{
		cfg:         cfg,
		commentRepo: commentRepo,
		postRepo:    postRepo,
	}
}
