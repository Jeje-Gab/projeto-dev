package usecase

import (
	"github.com/jeje-gab/projeto-dev/backend/internal/entity"
	"time"

	domain "github.com/jeje-gab/projeto-dev/backend/internal/declaration"
)

type ListUC struct {
	repo domain.Repository
}

func NewListUC(repo domain.Repository) *ListUC { return &ListUC{repo: repo} }

func (uc *ListUC) Execute(typ *string, month *string, limit, offset int) ([]entity.Declaration, error) {
	var t *time.Time
	if month != nil && *month != "" {
		// aceita "YYYY-MM"; se falhar o parse, ignora o filtro (mantém comportamento atual)
		if parsed, err := time.Parse("2006-01-02", *month+"-01"); err == nil {
			t = &parsed
		}
	}
	return uc.repo.List(typ, t, limit, offset)
}
