package service_test

import (
	"errors"
	"github.com/stretchr/testify/assert"
	"github.com/thxhix/go-loyaltyService/internal/config"
	customErrors "github.com/thxhix/go-loyaltyService/internal/errors"
	"github.com/thxhix/go-loyaltyService/internal/mocks"
	"github.com/thxhix/go-loyaltyService/internal/models"
	"github.com/thxhix/go-loyaltyService/internal/service"
	"testing"
)

func TestAuthService_Register_Success(t *testing.T) {
	mockRepo := new(mocks.RepositoryMock)
	cfg := &config.Config{SecretKey: "test-secret"}

	s := service.NewAuthService(mockRepo, cfg)

	cred := models.RegisterRequest{
		Login:    "testuser",
		Password: "pass123",
	}

	mockRepo.On("CheckAlreadyHasUser", cred.Login).Return(false, nil)
	mockRepo.On("RegisterUser", cred).Return(models.User{ID: 1}, nil)

	token, err := s.Register(cred)

	assert.NoError(t, err)
	assert.NotEmpty(t, token)
	mockRepo.AssertExpectations(t)
}

func TestAuthService_Register_AlreadyExists(t *testing.T) {
	mockRepo := new(mocks.RepositoryMock)
	cfg := &config.Config{SecretKey: "test-secret"}

	s := service.NewAuthService(mockRepo, cfg)

	cred := models.RegisterRequest{
		Login:    "testuser",
		Password: "pass123",
	}

	mockRepo.On("CheckAlreadyHasUser", cred.Login).Return(true, nil)

	token, err := s.Register(cred)

	assert.ErrorIs(t, err, customErrors.ErrAuthAlreadyRegistered)
	assert.Empty(t, token)
	mockRepo.AssertExpectations(t)
}

func TestAuthService_Register_RepoError(t *testing.T) {
	mockRepo := new(mocks.RepositoryMock)
	cfg := &config.Config{SecretKey: "test-secret"}

	s := service.NewAuthService(mockRepo, cfg)

	cred := models.RegisterRequest{
		Login:    "testuser",
		Password: "pass123",
	}

	mockRepo.On("CheckAlreadyHasUser", cred.Login).Return(false, nil)
	mockRepo.On("RegisterUser", cred).Return(models.User{}, errors.New("db error"))

	token, err := s.Register(cred)

	assert.Error(t, err)
	assert.Empty(t, token)
	mockRepo.AssertExpectations(t)
}

func TestAuthService_Login(t *testing.T) {
	mockRepo := new(mocks.RepositoryMock)
	cfg := &config.Config{SecretKey: "test-secret"}

	s := service.NewAuthService(mockRepo, cfg)

	cred := models.LoginRequest{
		Login:    "login",
		Password: "password",
	}

	user := models.User{
		ID:       1,
		Login:    "login",
		Password: "password",
	}

	mockRepo.On("TryLoginUser", cred).Return(user, nil)

	token, err := s.Login(cred)

	assert.NoError(t, err)
	assert.NotEmpty(t, token)
	mockRepo.AssertExpectations(t)
}

func TestAuthService_Login_WrongCred(t *testing.T) {
	mockRepo := new(mocks.RepositoryMock)
	cfg := &config.Config{SecretKey: "test-secret"}

	s := service.NewAuthService(mockRepo, cfg)

	cred := models.LoginRequest{
		Login:    "login",
		Password: "password",
	}

	mockRepo.On("TryLoginUser", cred).Return(models.User{}, customErrors.ErrAuthInvalidCredentials)

	token, err := s.Login(cred)

	assert.ErrorIs(t, err, customErrors.ErrAuthInvalidCredentials)
	assert.Empty(t, token)
	mockRepo.AssertExpectations(t)
}

func TestAuthService_Login_RepoError(t *testing.T) {
	mockRepo := new(mocks.RepositoryMock)
	cfg := &config.Config{SecretKey: "test-secret"}

	s := service.NewAuthService(mockRepo, cfg)

	cred := models.LoginRequest{
		Login:    "login",
		Password: "password",
	}

	mockRepo.On("TryLoginUser", cred).Return(models.User{}, errors.New("db error"))

	token, err := s.Login(cred)

	assert.Error(t, err)
	assert.Empty(t, token)
	mockRepo.AssertExpectations(t)
}
