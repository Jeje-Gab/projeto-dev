// internal/declaration/repository/update_status.go
package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type UpdateStatusRepo struct{ pool *pgxpool.Pool }

func NewUpdateStatusRepo(pool *pgxpool.Pool) *UpdateStatusRepo { return &UpdateStatusRepo{pool: pool} }

func (r *UpdateStatusRepo) Execute(id int64, status string) error {
	_, err := r.pool.Exec(context.Background(),
		`UPDATE project.declarations SET status=$2 WHERE id=$1`, id, status)
	return err
}
