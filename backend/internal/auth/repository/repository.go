package repository

import (
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jeje-gab/projeto-dev/backend/internal/entity"

	domain "github.com/jeje-gab/projeto-dev/backend/internal/auth"
)

type Repository struct {
	createUser     *CreateUserRepo
	getUserByEmail *GetUserByEmailRepo
}

func NewRepository(pool *pgxpool.Pool) domain.Repository {
	return &Repository{
		createUser:     NewCreateUserRepo(pool),
		getUserByEmail: NewGetUserByEmailRepo(pool),
	}
}

func (r *Repository) CreateUser(name, email, passwordHash string) (int64, error) {
	return r.createUser.Execute(name, email, passwordHash)
}

func (r *Repository) GetUserByEmail(email string) (*entity.UserAuth, error) {
	return r.getUserByEmail.Execute(email)
}
