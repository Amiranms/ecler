package service

import (
	"context"

	"ecler.com/m/domain"
)

// в тестах можно мокать Storage обычной
// реализцией через записиь в файл и обратно

type Repository interface {
	CreateUser(context.Context, domain.User) error
}

type Service struct {
	r Repository
}

func NewService(r Repository) *Service {
	return &Service{
		r: r,
	}
}
func (s *Service) CreateUser(ctx context.Context, user domain.User) error {
	return s.r.CreateUser(ctx, user)
}
