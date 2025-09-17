package repository

import (
	"context"
	"github.com/jackc/pgx/v5/pgxpool"
)

type CreateUserRepo struct {
	pool *pgxpool.Pool
}

func NewCreateUserRepo(pool *pgxpool.Pool) *CreateUserRepo {
	return &CreateUserRepo{
		pool: pool,
	}
}

func (r *CreateUserRepo) Execute(name, email, passwordHash string) (int64, error) {
	var id int64
	err := r.pool.QueryRow(context.Background(),
		`INSERT INTO project.users (name, email, password_hash) VALUES ($1,$2,$3) RETURNING id`,
		name, email, passwordHash).Scan(&id)
	return id, err
}
