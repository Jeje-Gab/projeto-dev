package usecase

import (
	domain "github.com/jeje-gab/projeto-dev/backend/internal/declaration"
	"github.com/jeje-gab/projeto-dev/backend/internal/entity"
)

type GetUC struct {
	repo domain.Repository
}

func NewGetUC(repo domain.Repository) *GetUC { return &GetUC{repo: repo} }

func (uc *GetUC) Execute(id int64) (*entity.Declaration, error) {
	return uc.repo.Get(id)
}
