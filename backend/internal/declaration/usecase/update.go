package usecase

import (
	domain "github.com/jeje-gab/projeto-dev/backend/internal/declaration"
)

type UpdateUC struct {
	repo domain.Repository
}

func NewUpdateUC(repo domain.Repository) *UpdateUC { return &UpdateUC{repo: repo} }

func (uc *UpdateUC) Execute(id int64, studentName, declType string) error {
	return uc.repo.UpdateBasic(id, studentName, declType)
}
