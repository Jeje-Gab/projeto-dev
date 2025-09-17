package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type UpdateBasicRepo struct{ pool *pgxpool.Pool }

func NewUpdateBasicRepo(pool *pgxpool.Pool) *UpdateBasicRepo { return &UpdateBasicRepo{pool: pool} }

func (r *UpdateBasicRepo) Execute(id int64, studentName, declType string) error {
	_, err := r.pool.Exec(
		context.Background(),
		`UPDATE project.declarations
		    SET student_name = $2,
		        declaration_type = $3
		  WHERE id = $1`,
		id, studentName, declType,
	)
	return err
}
