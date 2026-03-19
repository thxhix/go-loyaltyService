package handler

import (
	"github.com/mailru/easyjson"
	"github.com/thxhix/go-loyaltyService/internal/errors"
	"github.com/thxhix/go-loyaltyService/internal/middleware"
	"github.com/thxhix/go-loyaltyService/internal/models"
	"io"
	"net/http"
)

func (h *Handler) GetBalance(w http.ResponseWriter, r *http.Request) {
	var err error

	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		http.Error(w, "не удалось получить данные пользователя из токена", http.StatusInternalServerError)
		return
	}

	data, err := h.balanceService.GetUserBalance(userID)
	if err != nil {
		http.Error(w, "произошла неизвестная ошибка"+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if _, err := easyjson.MarshalToWriter(data, w); err != nil {
		http.Error(w, "не удалось сериализовать JSON", http.StatusInternalServerError)
		return
	}
}

func (h *Handler) Withdraw(w http.ResponseWriter, r *http.Request) {
	var err error

	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		http.Error(w, "не удалось получить данные пользователя из токена", http.StatusInternalServerError)
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "не удалось прочитать тело запроса", http.StatusInternalServerError)
		return
	}

	requestObj := &models.WithdrawRequest{}
	err = easyjson.Unmarshal(body, requestObj)
	if err != nil {
		http.Error(w, "тело запроса не соответсвует документации", http.StatusBadRequest)
		return
	}

	err = h.balanceService.MakeWithdraw(userID, requestObj)
	if err != nil {
		if err == errors.ErrWithdrawnRequestWrongOrder {
			http.Error(w, errors.ErrWithdrawnRequestWrongOrder.Error(), http.StatusUnprocessableEntity)
			return
		}
		if err == errors.ErrWithdrawnRequestSumIsInvalid {
			http.Error(w, errors.ErrWithdrawnRequestSumIsInvalid.Error(), http.StatusPaymentRequired)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func (h *Handler) WithdrawalsList(w http.ResponseWriter, r *http.Request) {
	var err error

	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		http.Error(w, "не удалось получить данные пользователя из токена", http.StatusInternalServerError)
	}

	list, err := h.balanceService.GetWithdrawalsList(userID)
	if err != nil {
		http.Error(w, "произошла неизвестная ошибка"+err.Error(), http.StatusInternalServerError)
		return
	}

	if len(list) == 0 {
		http.Error(w, errors.ErrWithdrawnListEmpty.Error(), http.StatusNoContent)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if _, err := easyjson.MarshalToWriter(list, w); err != nil {
		http.Error(w, "не удалось сериализовать JSON", http.StatusInternalServerError)
		return
	}
}
