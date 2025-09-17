package declaration

import (
	"github.com/jeje-gab/projeto-dev/backend/internal/entity"
	"time"
)

type Repository interface {
	Create(studentName, declType string) (int64, error)
	Get(id int64) (*entity.Declaration, error)
	List(filterType *string, filterMonth *time.Time, limit, offset int) ([]entity.Declaration, error)
	UpdateBasic(id int64, studentName, declType string) error
	Delete(id int64) error
	UpdateStatus(id int64, status string) error
	UpdateOutcome(id int64, status string, attachmentUUID, s3Key, fileURL *string, errMsg *string) error
}
