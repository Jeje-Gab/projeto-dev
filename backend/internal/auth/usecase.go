package auth

type JWT interface {
	Generate(userID string) (string, error)
}

type Usecase interface {
	Signup(name, email, password string) (int64, error) // retorna ID autoincremento
	Login(email, password string) (string, error)       // retorna JWT
}
