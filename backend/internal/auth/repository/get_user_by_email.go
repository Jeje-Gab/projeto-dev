package repository

import (
	"context"
	"errors"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jeje-gab/projeto-dev/backend/internal/entity"
)

type GetUserByEmailRepo struct {
	pool *pgxpool.Pool
}

func NewGetUserByEmailRepo(pool *pgxpool.Pool) *GetUserByEmailRepo {
	return &GetUserByEmailRepo{pool: pool}
}

func (r *GetUserByEmailRepo) Execute(email string) (*entity.UserAuth, error) {
	row := r.pool.QueryRow(context.Background(),
		`SELECT id, name, email, password_hash FROM project.users WHERE email=$1 LIMIT 1`, email)
	var u entity.UserAuth
	if err := row.Scan(&u.ID, &u.Name, &u.Email, &u.PasswordHash); err != nil {
		return nil, errors.New("not found")
	}
	return &u, nil
}
