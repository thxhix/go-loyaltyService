package handler

import (
	"github.com/mailru/easyjson"
	"github.com/thxhix/go-loyaltyService/internal/errors"
	"github.com/thxhix/go-loyaltyService/internal/middleware"
	"io"
	"net/http"
)

func (h *Handler) LoadOrder(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Content-Type") != "text/plain" {
		http.Error(w, "неверный запрос", http.StatusBadRequest)
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "не удалось прочитать тело запроса", http.StatusInternalServerError)
		return
	}

	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		http.Error(w, "не удалось получить данные пользователя из токена", http.StatusInternalServerError)
		return
	}

	err = h.orderService.LoadOrder(userID, string(body))
	if err != nil {
		if err == errors.ErrOrderInvalidNumber {
			http.Error(w, errors.ErrOrderInvalidNumber.Error(), http.StatusUnprocessableEntity)
			return
		}
		if err == errors.ErrOrderAlreadyExist {
			http.Error(w, errors.ErrOrderAlreadyExist.Error(), http.StatusOK)
			return
		}
		if err == errors.ErrOrderLoadedByOtherUser {
			http.Error(w, errors.ErrOrderLoadedByOtherUser.Error(), http.StatusConflict)
			return
		}
		http.Error(w, "произошла неизвестная ошибка"+err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusAccepted)
}

func (h *Handler) GetOrdersList(w http.ResponseWriter, r *http.Request) {
	var err error

	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		http.Error(w, "не удалось получить данные пользователя из токена", http.StatusInternalServerError)
		return
	}

	orders, err := h.orderService.GetOrdersList(userID)
	if err != nil {
		http.Error(w, "произошла неизвестная ошибка"+err.Error(), http.StatusInternalServerError)
		return
	}

	if len(orders) == 0 {
		http.Error(w, errors.ErrOrdersListEmpty.Error(), http.StatusNoContent)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if _, err := easyjson.MarshalToWriter(orders, w); err != nil {
		http.Error(w, "не удалось сериализовать JSON", http.StatusInternalServerError)
		return
	}
}
