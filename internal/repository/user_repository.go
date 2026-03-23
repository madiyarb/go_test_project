package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"main/internal/domain"
)

type userRepository struct {
	db *pgxpool.Pool
}

func NewUserRepository(db *pgxpool.Pool) UserRepository {
	return &userRepository{
		db: db,
	}
}

func (r *userRepository) GetUserByID(ctx context.Context, id int) (*domain.User, error) {
	query := `SELECT id, name FROM users WHERE id = $1`

	row := r.db.QueryRow(ctx, query, id)

	var user domain.User
	if err := row.Scan(&user.ID, &user.Username); err != nil {
		return nil, err
	}

	return &user, nil
}
