package comment

import (
	"context"
	"database/sql"
	"golang-tweets/internal/model"
)

func (r *commentRepository) GetCommentById(ctx context.Context, commentID int64) (*model.CommentModel, error) {
	query := `SELECT id, post_id, user_id, content, created_at, updated_at
	FROM comments
	WHERE id = ?`

	row := r.db.QueryRowContext(ctx, query, commentID)
	var model model.CommentModel

	err := row.Scan(&model.ID, &model.PostID, &model.UserID, &model.Content, &model.CreatedAt, &model.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}

		return nil, err
	}

	return &model, nil
}
