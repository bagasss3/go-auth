package service

import (
	"context"

	"github.com/bagasss3/go-auth/internal/errors"
	"github.com/bagasss3/go-auth/internal/helper"
	"github.com/guregu/null/v5"
	"github.com/oklog/ulid/v2"
	"github.com/sirupsen/logrus"

	"github.com/bagasss3/go-auth/pkg/model"
)

type userService struct {
	authorRepository model.UserRepository
}

func NewUserService(authorRepository model.UserRepository) model.UserMethodService {
	return &userService{
		authorRepository: authorRepository,
	}
}

func (s *userService) FindByID(ctx context.Context, id string) (*model.User, error) {
	log := logrus.WithFields(logrus.Fields{
		"user_id": id,
	})

	uid, err := ulid.Parse(id)
	if err != nil {
		err := errors.New(errors.ErrInvalidData, "invalid user ID format")
		log.Error(err)
		return nil, err
	}

	user, err := s.authorRepository.FindByID(ctx, uid)
	if err != nil {
		log.Error(err)
		return nil, err
	}

	if user == nil {
		err := errors.New(errors.ErrRecordNotFound, "user not found")
		log.Error(err)
		return nil, err
	}

	return user, nil
}

func (s *userService) Create(ctx context.Context, req *model.CreateUserRequest) (*model.User, error) {
	log := logrus.WithFields(logrus.Fields{
		"req": helper.ToJSON(req),
	})

	user := &model.User{
		Email: req.Email,
		Password: null.StringFrom(req.Password),
		Role: req.Role,
		Status: model.UserStatusActive,
	}

	result, err := s.authorRepository.Create(ctx, user)
	if err != nil {
		log.Error(err)
		return nil, err
	}

	return result, nil
}
