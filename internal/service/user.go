package service

import (
	"context"

	"go-backend/internal/domain"
)

type UserService struct {
	uow domain.UnitOfWork
}

func NewUserService(uow domain.UnitOfWork) *UserService {
	return &UserService{uow: uow}
}

func (s *UserService) GetByID(ctx context.Context, id string) (domain.User, error) {
	var out domain.User
	err := s.uow.WithinTx(ctx, func(ctx context.Context, tx domain.TxRepositories) error {
		u, err := tx.Users().FindByID(ctx, id)
		if err != nil {
			return err
		}
		out = u
		return nil
	})
	if err != nil {
		return domain.User{}, err
	}
	return out, nil
}

