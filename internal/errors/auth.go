package errors

import "errors"

var (
	ErrAuthAlreadyRegistered  = errors.New("такой пользователь уже существует")
	ErrAuthInvalidCredentials = errors.New("неверный логин или пароль")

	ErrAuthEmptyToken   = errors.New("не передан токен авторизации")
	ErrAuthInvalidToken = errors.New("передан неверный токен авторизации")
)
