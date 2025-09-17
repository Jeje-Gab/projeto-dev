package repository

import (
	"context"
	"database/sql"
	"github.com/jeje-gab/projeto-dev/backend/internal/entity"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type ListRepo struct{ pool *pgxpool.Pool }

func NewListRepo(pool *pgxpool.Pool) *ListRepo { return &ListRepo{pool: pool} }

func (r *ListRepo) Execute(filterType *string, filterMonth *time.Time, limit, offset int) ([]entity.Declaration, error) {
	query := `
SELECT id,
       student_name,
       declaration_type,
       status,
       created_at,
       attachment_uuid::text,
       s3_object_key,
       file_url
  FROM project.declarations
 WHERE 1=1`
	args := []any{}
	i := 1

	if filterType != nil && *filterType != "" {
		query += ` AND declaration_type = $` + itoa(i)
		args = append(args, *filterType)
		i++
	}
	if filterMonth != nil {
		query += ` AND date_trunc('month', created_at) = date_trunc('month', $` + itoa(i) + `::timestamp)`
		args = append(args, *filterMonth)
		i++
	}

	query += ` ORDER BY created_at DESC LIMIT $` + itoa(i) + ` OFFSET $` + itoa(i+1)
	args = append(args, limit, offset)

	rows, err := r.pool.Query(context.Background(), query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]entity.Declaration, 0) // garante [] e não null

	for rows.Next() {
		var d entity.Declaration
		// campos opcionais: use NullString e depois copie para *string
		var att, s3key, furl sql.NullString

		if err := rows.Scan(
			&d.ID,
			&d.StudentName,
			&d.DeclarationType,
			&d.Status,
			&d.CreatedAt,
			&att,
			&s3key,
			&furl,
		); err != nil {
			return nil, err
		}

		if att.Valid {
			v := att.String
			d.AttachmentUUID = &v
		}
		if s3key.Valid {
			v := s3key.String
			d.S3ObjectKey = &v
		}
		if furl.Valid {
			v := furl.String
			d.FileURL = &v
		}

		out = append(out, d)
	}
	return out, rows.Err()
}

func itoa(i int) string { return strconv.FormatInt(int64(i), 10) }
