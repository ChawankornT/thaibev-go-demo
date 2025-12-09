package user

import (
	"context"
	"errors"

	"github.com/ChawankornT/thaibev-go-demo/entity"
	"github.com/ChawankornT/thaibev-go-demo/usecase"
)

type service struct {
	repo usecase.UserRepository
}

func NewUserService(repo usecase.UserRepository) usecase.UserService {
	return  &service{repo: repo}
}

func (s *service) CreateUser(ctx context.Context, email, name string) (*entity.User, error) {
	if email == "" {return  nil, errors.New("email required")}

	user := &entity.User{
		Email: email,
		Name:  name,
	}

	return  s.repo.Create(ctx, user)
}

func (s *service) GetUser(ctx context.Context, id entity.UserID) (*entity.User, error) {
	return  s.repo.GetByID(ctx, id)
}