package postgres

import (
	"context"
	"database/sql"
	"github.com/thxhix/go-loyaltyService/internal/errors"
	"github.com/thxhix/go-loyaltyService/internal/models"
	"github.com/thxhix/go-loyaltyService/internal/security"
	"time"
)

func (p *PostgresRepository) CheckAlreadyHasUser(login string) (bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var exists bool
	query := `SELECT EXISTS(SELECT 1 FROM users WHERE login = $1)`
	err := p.db.QueryRowContext(ctx, query, login).Scan(&exists)
	return exists, err
}

func (p *PostgresRepository) RegisterUser(cred models.RegisterRequest) (models.User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var err error
	var user models.User

	cred.Password, err = security.HashPassword(cred.Password)
	if err != nil {
		return models.User{}, err
	}

	query := `INSERT INTO users (login, password) VALUES ($1, $2) RETURNING id, login, password`
	err = p.db.QueryRowContext(ctx, query, cred.Login, cred.Password).Scan(&user.ID, &user.Login, &user.Password)
	if err != nil {
		return models.User{}, err
	}
	return user, nil
}

func (p *PostgresRepository) TryLoginUser(cred models.LoginRequest) (models.User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var user models.User
	var err error

	query := `SELECT id, login, password FROM users WHERE login = $1`
	err = p.db.QueryRowContext(ctx, query, cred.Login).Scan(&user.ID, &user.Login, &user.Password)
	if err != nil {
		if err == sql.ErrNoRows {
			return models.User{}, errors.ErrAuthInvalidCredentials
		}
		return models.User{}, err
	}

	if !security.CheckPasswordHash(cred.Password, user.Password) {
		return models.User{}, errors.ErrAuthInvalidCredentials
	}

	return user, nil
}
