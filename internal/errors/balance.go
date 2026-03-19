package errors

import (
	"errors"
)

var (
	ErrWithdrawnRequestWrongOrder   = errors.New("указан неверный номер заказа")
	ErrWithdrawnRequestSumIsInvalid = errors.New("указана недоступная сумма вывода для заказа")

	ErrWithdrawnListEmpty = errors.New("у пользователя нет запрошенных выплат")
)
