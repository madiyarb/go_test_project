package repository

import (
	"context"

	"main/internal/domain"
)

type UserRepository interface {
	GetUserByID(ctx context.Context, id int) (*domain.User, error)
}
