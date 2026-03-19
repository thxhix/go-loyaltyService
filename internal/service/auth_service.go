package service

import (
	"github.com/thxhix/go-loyaltyService/internal/config"
	"github.com/thxhix/go-loyaltyService/internal/errors"
	"github.com/thxhix/go-loyaltyService/internal/models"
	"github.com/thxhix/go-loyaltyService/internal/repository"
	"github.com/thxhix/go-loyaltyService/internal/security"
	"strconv"
)

type AuthService interface {
	Register(cred models.RegisterRequest) (string, error)
	Login(cred models.LoginRequest) (string, error)
}

type authService struct {
	db  repository.Repository
	cfg *config.Config
}

func NewAuthService(repository repository.Repository, cfg *config.Config) AuthService {
	return &authService{
		db:  repository,
		cfg: cfg,
	}
}

func (s *authService) Register(cred models.RegisterRequest) (string, error) {
	var user models.User
	var token string

	alreadyRegistered, err := s.db.CheckAlreadyHasUser(cred.Login)
	if err != nil {
		return token, err
	}

	if alreadyRegistered {
		return token, errors.ErrAuthAlreadyRegistered
	}

	user, err = s.db.RegisterUser(cred)
	if err != nil {
		return token, err
	}

	token, err = security.GenerateToken(strconv.FormatInt(user.ID, 10), s.cfg)
	if err != nil {
		return token, err
	}

	return token, nil
}

func (s *authService) Login(cred models.LoginRequest) (string, error) {
	var user models.User
	var token string
	var err error

	user, err = s.db.TryLoginUser(cred)
	if err != nil {
		return token, err
	}

	token, err = security.GenerateToken(strconv.FormatInt(user.ID, 10), s.cfg)
	if err != nil {
		return token, err
	}

	return token, nil
}
