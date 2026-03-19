package worker

import (
	"context"
	"database/sql"
	"errors"
	"github.com/thxhix/go-loyaltyService/internal/config"
	customErrors "github.com/thxhix/go-loyaltyService/internal/errors"
	"github.com/thxhix/go-loyaltyService/internal/service"
	"log"
	"time"
)

var (
	ErrJobsFull    = errors.New("канал jobs полностью забит, пропустили")
	ErrRateLimited = errors.New("превышен лимит запросов")
	ErrEmptyOrders = errors.New("нет доступных для обработки заказов")
)

type AccrualWorker struct {
	accrualService     service.AccrualService
	adapterRateLimiter <-chan time.Time
	workerTick         *time.Ticker
	workerCount        int
	jobs               chan string
}

func NewAccrualWorker(s service.AccrualService, cfg *config.Config) *AccrualWorker {
	return &AccrualWorker{
		accrualService:     s,
		adapterRateLimiter: time.Tick(time.Minute / cfg.AccrualAdapterRateLimit),
		workerTick:         time.NewTicker(cfg.AccrualWorkerTickRate),
		workerCount:        cfg.AccrualWorkersCount,
		jobs:               make(chan string, cfg.AccrualWorkersCount),
	}
}

func (r *AccrualWorker) Start(ctx context.Context) {
	log.Println("* * * AccrualWorker запущен * * *")
	defer r.workerTick.Stop()

	for i := 0; i < r.workerCount; i++ {
		go r.worker(ctx, i)
	}

	for {
		select {
		case <-ctx.Done():
			return
		case <-r.workerTick.C:
			r.updateJobs(ctx)
		}
	}
}

func (r *AccrualWorker) updateJobs(ctx context.Context) {
	orders, err := r.accrualService.GetOrders(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			log.Print(ErrEmptyOrders.Error())
			return
		}
		log.Print(err.Error())
		return
	}

	for _, order := range orders {
		select {
		case <-ctx.Done():
			return
		case r.jobs <- order.Number:
		default:
			log.Print(ErrJobsFull.Error()+"\n", order.Number)
		}
	}
}

func (r *AccrualWorker) worker(ctx context.Context, id int) {
	for {
		select {
		case <-ctx.Done():
			return
		case orderNum := <-r.jobs:
			<-r.adapterRateLimiter
			err := r.accrualService.CheckAndUpdateOrder(ctx, orderNum)
			if err != nil {
				var tmErr *customErrors.ErrAccrualRequestCodeManyRequests
				if errors.As(err, &tmErr) {
					log.Print(ErrRateLimited.Error() + ", новая попытка через: " + tmErr.RetryAfter.String())
					go r.retryJobAfter(ctx, orderNum, tmErr.RetryAfter)
					continue
				}
				log.Printf("[worker %d] не удалось проверить заказ %s: %v", id, orderNum, err)
			}
		}
	}
}

func (r *AccrualWorker) retryJobAfter(ctx context.Context, orderNum string, after time.Duration) {
	select {
	case <-ctx.Done():
		return
	case <-time.After(after):
	}

	select {
	case r.jobs <- orderNum:
	default:
		log.Print(ErrJobsFull.Error() + "\n" + orderNum)
	}
}
