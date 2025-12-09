package usecase

import (
	"context"

	"github.com/ChawankornT/thaibev-go-demo/entity"
)

type UserRepository interface {
    Create(ctx context.Context, u *entity.User) (*entity.User, error)
    GetByID(ctx context.Context, id entity.UserID) (*entity.User, error)
    Update(ctx context.Context, u *entity.User) (*entity.User, error)
    Delete(ctx context.Context, id entity.UserID) error
}

type UserService interface {
    CreateUser(ctx context.Context, email, name string) (*entity.User, error)
    GetUser(ctx context.Context, id entity.UserID) (*entity.User, error)
}
