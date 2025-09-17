package usecase

import (
	"context"
	"github.com/jeje-gab/projeto-dev/backend/internal/entity"

	domain "github.com/jeje-gab/projeto-dev/backend/internal/declaration"
)

type Usecase struct {
	create *CreateUC
	get    *GetUC
	list   *ListUC
	update *UpdateUC
	delete *DeleteUC
}

func NewUseCase(repo domain.Repository, stream domain.Stream) domain.Usecase {
	return &Usecase{
		create: NewCreateUC(repo, stream),
		get:    NewGetUC(repo),
		list:   NewListUC(repo),
		update: NewUpdateUC(repo),
		delete: NewDeleteUC(repo),
	}
}

func (u *Usecase) Create(ctx context.Context, studentName, declType string) (int64, error) {
	return u.create.Execute(ctx, studentName, declType)
}

func (u *Usecase) Get(id int64) (*entity.Declaration, error) {
	return u.get.Execute(id)
}

func (u *Usecase) List(typ *string, month *string, limit, offset int) ([]entity.Declaration, error) {
	return u.list.Execute(typ, month, limit, offset)
}

func (u *Usecase) Update(id int64, studentName, declType string) error {
	return u.update.Execute(id, studentName, declType)
}

func (u *Usecase) Delete(id int64) error {
	return u.delete.Execute(id)
}
