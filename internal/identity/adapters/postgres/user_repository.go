package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sonyasyuy/chirp/internal/identity/domain"
)

type UserRepository struct {
	db *pgxpool.Pool
}

func NewUserRepository(pgPool *pgxpool.Pool) *UserRepository {
	return &UserRepository{db: pgPool}
}

func (r *UserRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {

	const query = "SELECT * FROM users WHERE id = $1"
	err := r.db.QueryRow(ctx, query, id).Scan(&domain.User{})

	if errors.Is(err, pgx.ErrNoRows()) {

	}
}
