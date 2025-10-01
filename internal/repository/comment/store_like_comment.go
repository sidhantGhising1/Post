package comment

import (
	"context"
	"golang-tweets/internal/model"
)

func (r *commentRepository) StoreLikeComment(ctx context.Context, model *model.CommentLikeModel) error {
	query := `INSERT into comment_likes (comment_id, user_id, created_at, updated_at)
	VALUES (?, ?, ?, ?)`

	_, err := r.db.ExecContext(ctx, query, model.CommentID, model.UserID, model.CreatedAt, model.UpdatedAt)
	return err
}
