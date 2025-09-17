package repository

import (
	"github.com/jackc/pgx/v5/pgxpool"
	"time"

	domain "github.com/jeje-gab/projeto-dev/backend/internal/declaration"
	entity "github.com/jeje-gab/projeto-dev/backend/internal/entity"
)

// Repository orquestra os sub-repositórios (cada caso de uso em um arquivo)
type Repository struct {
	create        *CreateRepo
	get           *GetRepo
	list          *ListRepo
	updateBasic   *UpdateBasicRepo
	updateOutcome *UpdateOutcomeRepo
	delete        *DeleteRepo
	updateStatus  *UpdateStatusRepo
}

func NewRepository(pool *pgxpool.Pool) domain.Repository {
	return &Repository{
		create:        NewCreateRepo(pool),
		get:           NewGetRepo(pool),
		list:          NewListRepo(pool),
		updateBasic:   NewUpdateBasicRepo(pool),
		updateOutcome: NewUpdateOutcomeRepo(pool),
		delete:        NewDeleteRepo(pool),
		updateStatus:  NewUpdateStatusRepo(pool),
	}
}

func (r *Repository) Create(studentName, declType string) (int64, error) {
	return r.create.Execute(studentName, declType)
}

func (r *Repository) Get(id int64) (*entity.Declaration, error) {
	return r.get.Execute(id)
}

func (r *Repository) List(filterType *string, filterMonth *time.Time, limit, offset int) ([]entity.Declaration, error) {
	return r.list.Execute(filterType, filterMonth, limit, offset)
}

func (r *Repository) UpdateBasic(id int64, studentName, declType string) error {
	return r.updateBasic.Execute(id, studentName, declType)
}

func (r *Repository) UpdateOutcome(id int64, status string, attachmentUUID, s3Key, fileURL *string, errMsg *string) error {
	return r.updateOutcome.Execute(id, status, attachmentUUID, s3Key, fileURL, errMsg)
}

func (r *Repository) Delete(id int64) error {
	return r.delete.Execute(id)
}

func (r *Repository) UpdateStatus(id int64, status string) error {
	return r.updateStatus.Execute(id, status)
}
