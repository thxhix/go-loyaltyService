package postgres

import (
	"context"
	"database/sql"
	"github.com/thxhix/go-loyaltyService/internal/models"
	"time"
)

func (p *PostgresRepository) GetOrderByNumber(number string) (models.Order, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var err error
	var order models.Order

	query := `SELECT id, number, status, accrual, withdrawn, user_id FROM orders WHERE number = $1;`
	err = p.db.QueryRowContext(ctx, query, number).Scan(&order.ID, &order.Number, &order.Status, &order.Accrual, &order.Withdrawn, &order.UserID)
	if err != nil {
		return models.Order{}, err
	}
	return order, err
}

func (p *PostgresRepository) AddOrder(order *models.Order) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var err error

	query := `INSERT INTO orders (number, user_id) VALUES ($1, $2)`
	_, err = p.db.ExecContext(ctx, query, order.Number, order.UserID)

	return err
}

func (p *PostgresRepository) GetOrdersByUser(userID string) (models.OrderResponseList, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var err error

	query := `SELECT number, status, accrual, created_at FROM orders WHERE user_id = $1 ORDER BY created_at DESC;`
	rows, err := p.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, err
	}

	var orders models.OrderResponseList
	var accrual sql.NullFloat64

	for rows.Next() {
		order := &models.OrderResponse{}
		err := rows.Scan(&order.Number, &order.Status, &accrual, &order.CreatedAt)
		if err != nil {
			return nil, err
		}
		order.FormatFields(&accrual)

		orders = append(orders, order)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return orders, err
}

func (p *PostgresRepository) GetUnreadyOrders() (models.OrderList, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var err error

	query := `SELECT id, number, user_id, status FROM orders WHERE status IN ($1, $2);`
	rows, err := p.db.QueryContext(ctx, query, models.StatusNew, models.StatusProcessing)
	if err != nil {
		return nil, err
	}

	var orders models.OrderList

	for rows.Next() {
		order := &models.Order{}
		err := rows.Scan(&order.ID, &order.Number, &order.UserID, &order.Status)
		if err != nil {
			return nil, err
		}

		orders = append(orders, order)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return orders, err
}

func (p *PostgresRepository) UpdateOrderStatus(order *models.Order) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var err error

	query := `UPDATE orders SET status = $1, accrual = $2 WHERE number = $3;`
	_, err = p.db.ExecContext(ctx, query, order.Status, order.Accrual, order.Number)

	return err
}
