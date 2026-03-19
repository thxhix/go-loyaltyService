package accrual

import (
	"encoding/json"
	"fmt"
	"github.com/thxhix/go-loyaltyService/internal/config"
	"github.com/thxhix/go-loyaltyService/internal/errors"
	"github.com/thxhix/go-loyaltyService/internal/models"
	"net/http"
	"strconv"
	"time"
)

type AccrualClient interface {
	GetOrderStatus(orderNumber string) (*models.AccrualResponseDTO, error)
}

type HTTPAccrualClient struct {
	baseURL string
	client  *http.Client
}

func NewHTTPAccrualClient(cfg *config.Config) *HTTPAccrualClient {
	return &HTTPAccrualClient{
		baseURL: cfg.AccrualBaseURL,
		client:  &http.Client{Timeout: 5 * time.Second},
	}
}

func (c *HTTPAccrualClient) GetOrderStatus(orderNumber string) (*models.AccrualResponseDTO, error) {
	url := fmt.Sprintf("%s/api/orders/%s", c.baseURL, orderNumber)

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK:
		var response models.AccrualResponseDTO
		if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
			return nil, errors.ErrAccrualRequestDecode
		}
		return &response, nil

	case http.StatusNoContent:
		return nil, errors.ErrAccrualRequestCodeEmpty

	case http.StatusTooManyRequests:
		retryAfter := time.Minute
		if retryHeader := resp.Header.Get("Retry-After"); retryHeader != "" {
			if seconds, err := strconv.Atoi(retryHeader); err == nil {
				retryAfter = time.Duration(seconds) * time.Second
			} else if t, err := http.ParseTime(retryHeader); err == nil {
				retryAfter = time.Until(t)
			}
		}
		return nil, &errors.ErrAccrualRequestCodeManyRequests{RetryAfter: retryAfter}

	case http.StatusInternalServerError:
		return nil, errors.ErrAccrualRequestCodeInternal

	default:
		return nil, errors.ErrAccrualRequestCode
	}
}
