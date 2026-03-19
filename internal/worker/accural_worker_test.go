package worker

import (
	"context"
	"fmt"
	"github.com/thxhix/go-loyaltyService/internal/config"
	"github.com/thxhix/go-loyaltyService/internal/models"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/thxhix/go-loyaltyService/internal/errors"
)

type MockAccrualService struct {
	GetOrdersFunc           func(ctx context.Context) (models.OrderList, error)
	CheckAndUpdateOrderFunc func(ctx context.Context, orderNumber string) error
}

func (m *MockAccrualService) GetOrders(ctx context.Context) (models.OrderList, error) {
	if m.GetOrdersFunc != nil {
		return m.GetOrdersFunc(ctx)
	}
	return nil, nil
}

func (m *MockAccrualService) CheckAndUpdateOrder(ctx context.Context, orderNumber string) error {
	if m.CheckAndUpdateOrderFunc != nil {
		return m.CheckAndUpdateOrderFunc(ctx, orderNumber)
	}
	return nil
}

func TestWorker_updateJobs(t *testing.T) {
	ctx := context.Background()

	mockService := &MockAccrualService{
		GetOrdersFunc: func(ctx context.Context) (models.OrderList, error) {
			return models.OrderList{
				{Number: "orderA"},
				{Number: "orderB"},
			}, nil
		},
	}

	cfg := &config.Config{
		AccrualAdapterRateLimit: 100,
		AccrualWorkerTickRate:   time.Second,
		AccrualWorkersCount:     5,
	}

	w := NewAccrualWorker(mockService, cfg)

	for i := 0; i < cap(w.jobs); i++ {
		select {
		case <-w.jobs:
		default:
		}
	}

	// Запускаем
	w.updateJobs(ctx)

	count := 0
Loop:
	for {
		select {
		case <-w.jobs:
			count++
			if count == 2 {
				break Loop
			}
		case <-time.After(100 * time.Millisecond):
			break Loop
		}
	}

	if count != 2 {
		t.Errorf("ожидалось 2 заказа в jobs, получили %d", count)
	}
}

func TestWorker_worker_Success(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var called atomic.Bool
	var wg sync.WaitGroup

	mockService := &MockAccrualService{
		CheckAndUpdateOrderFunc: func(ctx context.Context, orderNum string) error {
			defer wg.Done() // сигнализируем, что работа выполнена
			called.Store(true)
			if orderNum != "123" {
				t.Errorf("ожидали orderNum '123', получили '%s'", orderNum)
			}
			return nil
		},
	}

	cfg := &config.Config{
		AccrualAdapterRateLimit: 100,
		AccrualWorkerTickRate:   time.Second,
		AccrualWorkersCount:     1,
	}

	w := NewAccrualWorker(mockService, cfg)

	// канал с буфером, чтобы запись не блокировала
	w.jobs = make(chan string, 1)
	limiter := make(chan time.Time, 1) // обычный двунаправленный канал
	limiter <- time.Now()              // можно отправить
	w.adapterRateLimiter = limiter     // присвоить receive-only в воркере

	// ожидаем 1 работу
	wg.Add(1)

	// запускаем настоящий циклический воркер
	go w.worker(ctx, 0)

	// отправляем задание
	w.jobs <- "123"

	// ждем завершения обработки всех заданий
	wg.Wait()

	if !called.Load() {
		t.Error("CheckAndUpdateOrder не вызвался")
	}
}

func TestWorker_worker_Error(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	mockService := &MockAccrualService{
		CheckAndUpdateOrderFunc: func(ctx context.Context, orderNum string) error {
			return fmt.Errorf("неизвестная ошибка")
		},
	}

	cfg := &config.Config{
		AccrualAdapterRateLimit: 100,
		AccrualWorkerTickRate:   time.Second,
		AccrualWorkersCount:     1,
	}

	w := NewAccrualWorker(mockService, cfg)
	limiter := make(chan time.Time, 1)
	limiter <- time.Now()
	w.adapterRateLimiter = limiter

	w.jobs <- "fail-order"

	go w.worker(ctx, 1)

	time.Sleep(50 * time.Millisecond)

	select {
	case <-w.jobs:
		t.Error("заказ не должен попадать обратно в очередь при обычной ошибке")
	default:
	}
}

func TestWorker_RateLimitRetry(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	orderNum := "order123"

	mockService := &MockAccrualService{
		GetOrdersFunc: func(ctx context.Context) (models.OrderList, error) {
			return models.OrderList{}, nil
		},
		CheckAndUpdateOrderFunc: func(ctx context.Context, orderNumber string) error {
			return &errors.ErrAccrualRequestCodeManyRequests{RetryAfter: 20 * time.Millisecond}
		},
	}

	cfg := &config.Config{
		AccrualAdapterRateLimit: 100,
		AccrualWorkerTickRate:   50 * time.Millisecond,
		AccrualWorkersCount:     1,
	}

	w := NewAccrualWorker(mockService, cfg)

	ch := make(chan time.Time, 1)
	ch <- time.Now()
	w.adapterRateLimiter = ch

	w.jobs <- orderNum

	go w.worker(ctx, 1)

	select {
	case got := <-w.jobs:
		if got != orderNum {
			t.Errorf("ожидали заказ %q, получили %q", orderNum, got)
		}
	case <-time.After(200 * time.Millisecond):
		t.Error("заказ не попал обратно в очередь после retry")
	}
}
