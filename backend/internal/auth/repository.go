package auth

import "github.com/jeje-gab/projeto-dev/backend/internal/entity"

type Repository interface {
	CreateUser(name, email, passwordHash string) (int64, error)
	GetUserByEmail(email string) (*entity.UserAuth, error)
}
