package usecase

import (
	entity "github.com/jeje-gab/projeto-dev/backend/internal/entity"
	domain "github.com/jeje-gab/projeto-dev/backend/internal/user"
)

type ListUC struct{ repo domain.Repository }

func NewListUC(repo domain.Repository) *ListUC { return &ListUC{repo: repo} }

func (uc *ListUC) Execute(limit, offset int) ([]entity.User, error) {
	return uc.repo.List(limit, offset)
}
