package usecase

import (
	"errors"
	"github.com/jeje-gab/projeto-dev/backend/internal/auth"
	domain "github.com/jeje-gab/projeto-dev/backend/internal/auth"
	"golang.org/x/crypto/bcrypt"
	"strconv"
)

type login struct {
	repo auth.Repository
	jwt  domain.JWT
}

func NewLogin(repo auth.Repository, jwt domain.JWT) *login {
	return &login{
		repo: repo,
		jwt:  jwt,
	}
}

func (u *login) Execute(email, password string) (string, error) {
	user, err := u.repo.GetUserByEmail(email)
	if err != nil || user == nil {
		return "", errors.New("invalid credentials")
	}
	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)) != nil {
		return "", errors.New("invalid credentials")
	}
	// jwt espera string; convertemos o ID int64 para string
	return u.jwt.Generate(strconv.FormatInt(user.ID, 10))
}
