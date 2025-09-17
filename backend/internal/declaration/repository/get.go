package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	entity "github.com/jeje-gab/projeto-dev/backend/internal/entity"
)

type GetRepo struct{ pool *pgxpool.Pool }

func NewGetRepo(pool *pgxpool.Pool) *GetRepo { return &GetRepo{pool: pool} }

func (r *GetRepo) Execute(id int64) (*entity.Declaration, error) {
	var d entity.Declaration
	err := r.pool.QueryRow(
		context.Background(),
		`SELECT id,
		        student_name,
		        declaration_type,
		        status,
		        created_at,
		        attachment_uuid::text,
		        s3_object_key,
		        file_url
		   FROM project.declarations
		  WHERE id = $1`,
		id,
	).Scan(
		&d.ID,
		&d.StudentName,
		&d.DeclarationType,
		&d.Status,
		&d.CreatedAt,
		&d.AttachmentUUID,
		&d.S3ObjectKey,
		&d.FileURL,
	)
	if err != nil {
		return nil, err
	}
	return &d, nil
}
