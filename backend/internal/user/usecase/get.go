package usecase

import (
	entity "github.com/jeje-gab/projeto-dev/backend/internal/entity"
	domain "github.com/jeje-gab/projeto-dev/backend/internal/user"
)

type GetUC struct{ repo domain.Repository }

func NewGetUC(repo domain.Repository) *GetUC { return &GetUC{repo: repo} }

func (uc *GetUC) Execute(id int64) (*entity.User, error) {
	return uc.repo.Get(id)
}
