package usecase

import (
	domain "github.com/jeje-gab/projeto-dev/backend/internal/auth"
)

type UseCase struct {
	signUp *SignUp
	login  *login
}

func NewUseCase(repo domain.Repository, jwt domain.JWT) domain.Usecase {
	return &UseCase{
		signUp: NewSignUp(repo),
		login:  NewLogin(repo, jwt),
	}
}

func (u *UseCase) Signup(name, email, password string) (int64, error) {
	return u.signUp.Execute(name, email, password)
}

func (u *UseCase) Login(email, password string) (string, error) {
	return u.login.Execute(email, password)
}
