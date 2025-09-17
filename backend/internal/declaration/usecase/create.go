package usecase

import (
	"context"

	domain "github.com/jeje-gab/projeto-dev/backend/internal/declaration"
)

type CreateUC struct {
	repo   domain.Repository
	stream domain.Stream
}

func NewCreateUC(repo domain.Repository, stream domain.Stream) *CreateUC {
	return &CreateUC{repo: repo, stream: stream}
}

func (uc *CreateUC) Execute(ctx context.Context, studentName, declType string) (int64, error) {
	id, err := uc.repo.Create(studentName, declType)
	if err != nil {
		return 0, err
	}

	if err := uc.repo.UpdateStatus(id, "PROCESSANDO"); err != nil {
		return 0, err
	}

	_ = uc.stream.PublishCreate(ctx, id, studentName, declType)

	return id, nil
}
