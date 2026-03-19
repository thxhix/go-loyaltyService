package postgres

import (
	"context"
	"fmt"
	"github.com/thxhix/go-loyaltyService/internal/errors"
	"github.com/thxhix/go-loyaltyService/internal/models"
	"time"
)

func (p *PostgresRepository) GetUserCurrentBalance(userID string) (float64, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	query := `
        SELECT
            COALESCE(SUM(o.accrual), 0) - COALESCE((
                SELECT SUM(w.sum) FROM withdrawals w WHERE w.user_id = $1
            ), 0)
        FROM orders o
        WHERE o.user_id = $1 AND o.status = $2;
    `

	var balance float64

	err := p.db.QueryRowContext(ctx, query, userID, models.StatusProcessed).Scan(&balance)
	if err != nil {
		return 0, err
	}

	return balance, nil
}

func (p *PostgresRepository) GetUserWithdrawalBalance(userID string) (float64, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	query := `SELECT COALESCE(SUM(sum), 0) FROM withdrawals WHERE user_id = $1;`

	var balance float64

	err := p.db.QueryRowContext(ctx, query, userID).Scan(&balance)
	if err != nil {
		return 0, err
	}

	return balance, nil
}

func (p *PostgresRepository) CreateWithdraw(userID string, orderNumber string, sum float64) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	balance, err := p.GetUserCurrentBalance(userID)
	if err != nil {
		return err
	}

	if sum > balance {
		return fmt.Errorf("%w: доступная сумма: %.2f", errors.ErrWithdrawnRequestSumIsInvalid, balance)
	}

	tx, err := p.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		} else {
			err = tx.Commit()
		}
	}()

	insertQuery := `
        INSERT INTO withdrawals (user_id, order_number, sum)
        VALUES ($1, $2, $3);
    `
	if _, err = tx.ExecContext(ctx, insertQuery, userID, orderNumber, sum); err != nil {
		return err
	}

	return nil
}

func (p *PostgresRepository) GetUserWithdrawals(userID string) (models.WithdrawalsResponseList, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var err error

	query := `SELECT order_number, sum, created_at FROM withdrawals WHERE user_id = $1 ORDER BY created_at DESC;`
	rows, err := p.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, err
	}

	var list models.WithdrawalsResponseList

	for rows.Next() {
		el := &models.WithdrawalsResponse{}
		err := rows.Scan(&el.OrderNumber, &el.Amount, &el.ProcessedAt)
		if err != nil {
			return nil, err
		}
		el.FormatFields()

		list = append(list, el)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return list, err
}
