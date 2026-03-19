package accrual_test

import (
	"github.com/stretchr/testify/assert"
	"github.com/thxhix/go-loyaltyService/internal/adapter/accrual"
	"github.com/thxhix/go-loyaltyService/internal/config"
	"github.com/thxhix/go-loyaltyService/internal/errors"
	"github.com/thxhix/go-loyaltyService/internal/models"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func newTestClient(handler http.HandlerFunc) (*accrual.HTTPAccrualClient, func()) {
	server := httptest.NewServer(handler)
	cfg := &config.Config{AccrualBaseURL: server.URL}
	client := accrual.NewHTTPAccrualClient(cfg)
	return client, server.Close
}

func TestGetOrderStatus_OK(t *testing.T) {
	body := `{"order":"123","status":"PROCESSED","accrual":42.5}`
	client, closeFn := newTestClient(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, body)
	})
	defer closeFn()

	resp, err := client.GetOrderStatus("123")
	assert.NoError(t, err)
	assert.Equal(t, "123", resp.Order)
	assert.Equal(t, models.StatusProcessedAccrual, resp.Status)
	assert.Equal(t, 42.5, resp.Accrual)
}

func TestGetOrderStatus_DecodeError(t *testing.T) {
	client, closeFn := newTestClient(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, "{invalid_json}")
	})
	defer closeFn()

	_, err := client.GetOrderStatus("123")
	assert.ErrorIs(t, err, errors.ErrAccrualRequestDecode)
}

func TestGetOrderStatus_NoContent(t *testing.T) {
	client, closeFn := newTestClient(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	defer closeFn()

	_, err := client.GetOrderStatus("123")
	assert.ErrorIs(t, err, errors.ErrAccrualRequestCodeEmpty)
}

func TestGetOrderStatus_TooManyRequests_WithSeconds(t *testing.T) {
	client, closeFn := newTestClient(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Retry-After", "2")
		w.WriteHeader(http.StatusTooManyRequests)
	})
	defer closeFn()

	_, err := client.GetOrderStatus("123")
	var rateErr *errors.ErrAccrualRequestCodeManyRequests
	assert.ErrorAs(t, err, &rateErr)
	assert.GreaterOrEqual(t, rateErr.RetryAfter, 2*time.Second)
}

func TestGetOrderStatus_TooManyRequests_WithHTTPDate(t *testing.T) {
	future := time.Now().Add(5 * time.Second).UTC().Format(http.TimeFormat)
	client, closeFn := newTestClient(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Retry-After", future)
		w.WriteHeader(http.StatusTooManyRequests)
	})
	defer closeFn()

	_, err := client.GetOrderStatus("123")
	var rateErr *errors.ErrAccrualRequestCodeManyRequests
	assert.ErrorAs(t, err, &rateErr)
	assert.GreaterOrEqual(t, rateErr.RetryAfter, 4*time.Second)
}

func TestGetOrderStatus_InternalServerError(t *testing.T) {
	client, closeFn := newTestClient(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	})
	defer closeFn()

	_, err := client.GetOrderStatus("123")
	assert.ErrorIs(t, err, errors.ErrAccrualRequestCodeInternal)
}

func TestGetOrderStatus_UnexpectedStatus(t *testing.T) {
	client, closeFn := newTestClient(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTeapot) // 418
	})
	defer closeFn()

	_, err := client.GetOrderStatus("123")
	assert.ErrorIs(t, err, errors.ErrAccrualRequestCode)
}
