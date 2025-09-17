package declaration

import (
	"context"
	"github.com/jeje-gab/projeto-dev/backend/internal/entity"
)

type Stream interface {
	PublishCreate(ctx context.Context, id int64, studentName, declType string) error
}

type Usecase interface {
	Create(ctx context.Context, studentName, declType string) (int64, error)
	Get(id int64) (*entity.Declaration, error)
	List(typ *string, month *string, limit, offset int) ([]entity.Declaration, error)
	Update(id int64, studentName, declType string) error
	Delete(id int64) error
}
