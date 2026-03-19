package handler

import (
	"github.com/mailru/easyjson"
	"github.com/thxhix/go-loyaltyService/internal/errors"
	"github.com/thxhix/go-loyaltyService/internal/models"
	"io"
	"net/http"
)

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "не удалось прочитать тело запроса", http.StatusInternalServerError)
		return
	}
	// Проверяем json, если соответсвует – записываем в переменную
	requestObj := &models.RegisterRequest{}
	err = easyjson.Unmarshal(body, requestObj)
	if err != nil {
		http.Error(w, "тело запроса не соответсвует документации", http.StatusBadRequest)
		return
	}

	token, err := h.authService.Register(*requestObj)
	if err != nil {
		if err == errors.ErrAuthAlreadyRegistered {
			http.Error(w, errors.ErrAuthAlreadyRegistered.Error(), http.StatusConflict)
			return
		}
		http.Error(w, "произошла неизвестная ошибка", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Authorization", "Bearer "+token)
	w.WriteHeader(http.StatusOK)
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "не удалось прочитать тело запроса", http.StatusInternalServerError)
		return
	}
	// Проверяем json, если соответсвует – записываем в переменную
	requestObj := &models.LoginRequest{}
	err = easyjson.Unmarshal(body, requestObj)
	if err != nil {
		http.Error(w, "тело запроса не соответсвует документации", http.StatusBadRequest)
		return
	}

	token, err := h.authService.Login(*requestObj)
	if err != nil {
		if err == errors.ErrAuthInvalidCredentials {
			http.Error(w, errors.ErrAuthInvalidCredentials.Error(), http.StatusUnauthorized)
			return
		}
		http.Error(w, "произошла неизвестная ошибка"+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Authorization", "Bearer "+token)
	w.WriteHeader(http.StatusOK)
}
