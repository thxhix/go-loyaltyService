package errors

import (
	"errors"
	"fmt"
	"time"
)

type ErrAccrualRequestCodeManyRequests struct {
	RetryAfter time.Duration
}

func (e *ErrAccrualRequestCodeManyRequests) Error() string {
	return fmt.Sprintf("превышено количество запросов к сервису, новая попытка через %s", e.RetryAfter)
}

var (
	ErrAccrualRequestCode         = errors.New("вернулся неизвестный код ответа")
	ErrAccrualRequestCodeEmpty    = errors.New("заказ не зарегистрирован в системе расчёта")
	ErrAccrualRequestCodeInternal = errors.New("внутренняя ошибка сервера расчета")

	ErrAccrualRequestDecode = errors.New("не удалось декодировать ответ")

	ErrAccrualRequestStatusInvalid = errors.New("вернулся неизвестный статус заказа")
)
