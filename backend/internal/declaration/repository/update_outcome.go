package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type UpdateOutcomeRepo struct{ pool *pgxpool.Pool }

func NewUpdateOutcomeRepo(pool *pgxpool.Pool) *UpdateOutcomeRepo {
	return &UpdateOutcomeRepo{pool: pool}
}

// errMsg mantido na assinatura caso faça parte da interface de domínio (aqui não usado).
func (r *UpdateOutcomeRepo) Execute(
	id int64,
	status string,
	attachmentUUID, s3Key, fileURL *string,
	errMsg *string,
) error {
	_, err := r.pool.Exec(
		context.Background(),
		`UPDATE project.declarations
		    SET status = $2,
		        attachment_uuid = $3::uuid,
		        s3_object_key = $4,
		        file_url = $5
		  WHERE id = $1`,
		id, status, attachmentUUID, s3Key, fileURL,
	)
	return err
}
