package errors

import "errors"

var (
	ErrOrderInvalidNumber     = errors.New("передан номер заказа в неверном формате")
	ErrOrderAlreadyExist      = errors.New("вы уже загружали заказ с таким номером")
	ErrOrderLoadedByOtherUser = errors.New("такой номер заказа был загружен другим пользователем")

	ErrOrdersListEmpty = errors.New("список пуст")
)
