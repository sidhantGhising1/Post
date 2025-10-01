package comment

import (
	"context"
	"database/sql"
	"golang-tweets/internal/model"
)

type CommentRepository interface {
	StoreComment(ctx context.Context, model *model.CommentModel) error
	GetCommentById(ctx context.Context, commentID int64) (*model.CommentModel, error)
	IsUserAlreadyLikeComment(ctx context.Context, commentID, userID int64) (bool, error)
	DeleteLikeComment(ctx context.Context, commentID, userID int64) error
	StoreLikeComment(ctx context.Context, model *model.CommentLikeModel) error
	GetCommentsByPostIDs(ctx context.Context, postIDs []int64) ([]model.CommentModel, error)
}

type commentRepository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) CommentRepository {
	return &commentRepository{
		db: db,
	}

}
