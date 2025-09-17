package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type CreateRepo struct{ pool *pgxpool.Pool }

func NewCreateRepo(pool *pgxpool.Pool) *CreateRepo { return &CreateRepo{pool: pool} }

func (r *CreateRepo) Execute(studentName, declType string) (int64, error) {
	var id int64
	err := r.pool.QueryRow(
		context.Background(),
		`INSERT INTO project.declarations (student_name, declaration_type)
		 VALUES ($1, $2) RETURNING id`,
		studentName, declType,
	).Scan(&id)
	return id, err
}
