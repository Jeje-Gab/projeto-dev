package usecase

import (
	"github.com/jeje-gab/projeto-dev/backend/internal/auth"
	"golang.org/x/crypto/bcrypt"
)

type SignUp struct {
	repo auth.Repository
}

func NewSignUp(repo auth.Repository) *SignUp {
	return &SignUp{repo: repo}
}

func (u *SignUp) Execute(name, email, password string) (int64, error) {
	hash, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return u.repo.CreateUser(name, email, string(hash))
}
