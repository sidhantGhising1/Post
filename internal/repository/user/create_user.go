package user

import (
	"context"
	"golang-tweets/internal/model"
)

func (r *userRepository) CreateUser(ctx context.Context, model *model.UserModel) (int64, error) {
	query := `INSERT INTO users (email, username, password, created_at, updated_at)
						VALUES (?, ?, ?, ?, ?)`

	result, err := r.db.ExecContext(ctx, query, model.Email, model.Username, model.Password, model.CreatedAt, model.UpdateAt)
	if err != nil {
		return 0, err
	}

	userID, _ := result.LastInsertId()

	return userID, nil
}
