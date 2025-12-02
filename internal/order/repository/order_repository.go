package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"wheres-my-pizza/internal/order/domain/models"
	"wheres-my-pizza/internal/order/domain/ports"
	shared "wheres-my-pizza/internal/shared/postgres"
)

var ErrDBNoConnection = errors.New("DB no connection")

type OrderRepository struct {
	db            *shared.DB
	statusLogRepo ports.StatusRepository
}

func NewOrderRepository(db *shared.DB, statusLogRepo ports.StatusRepository) ports.OrderRepository {
	return &OrderRepository{
		db:            db,
		statusLogRepo: statusLogRepo,
	}
}

func (o *OrderRepository) GetByID(ctx context.Context, id string) (*models.Order, error) {
	tx, err := o.db.GetConn().BeginTx(ctx, nil)
	if err != nil {
		return nil, ErrDBNoConnection
	}

	defer tx.Rollback()

	orderQuery := `SELECT * FROM orders WHERE number = $1`
	row := tx.QueryRowContext(ctx, orderQuery, id)

	var order models.Order
	if err := row.Scan(
		&order.ID,
		&order.CreatedAt,
		&order.UpdatedAt,
		&order.Number,
		&order.CustomerName,
		&order.Type,
		&order.TableNumber,
		&order.DeliveryAddress,
		&order.TotalAmount,
		&order.Priority,
		&order.Status,
		&order.ProcessedBy,
		&order.CompletedAt,
	); err != nil {
		return nil, err
	}

	orderItemsQuery := `SELECT * FROM order_items WHERE order_id = $1`
	rows, err := tx.QueryContext(ctx, orderItemsQuery, order.ID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var item models.OrderItem
		if err := rows.Scan(
			&item.ID,
			&item.CreatedAt,
			&item.OrderID,
			&item.Name,
			&item.Quantity,
			&item.Price,
		); err != nil {
			return nil, err
		}
		order.OrderItems = append(order.OrderItems, &item)
	}

	return &order, nil
}

func (o *OrderRepository) Save(ctx context.Context, order *models.Order) (string, error) {
	tx, err := o.db.GetConn().BeginTx(ctx, nil)
	if err != nil {
		return "", ErrDBNoConnection
	}

	defer tx.Rollback()

	nextOrderNumber, err := o.getNextOrderNumber(ctx, order.CreatedAt)
	if err != nil {
		return "", err
	}

	orderNumber := fmt.Sprintf("ORD_%s_%03d", time.Now().Format("20060102"), nextOrderNumber)

	orderQuery := `INSERT INTO orders (created_at, updated_at, number, customer_name, type, table_number, delivery_address, total_amount, priority, status, processed_by, completed_at) 
	VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12) RETURNING id`

	err = tx.QueryRowContext(ctx, orderQuery,
		order.CreatedAt,
		order.UpdatedAt,
		orderNumber,
		order.CustomerName,
		order.Type,
		order.TableNumber,
		order.DeliveryAddress,
		order.TotalAmount,
		order.Priority,
		order.Status,
		order.ProcessedBy,
		order.CompletedAt,
	).Scan(&order.ID)
	if err != nil {
		return "", err
	}

	for _, item := range order.OrderItems {
		itemQuery := `INSERT INTO order_items (created_at, order_id, name, quantity, price) 
		VALUES ($1, $2, $3, $4, $5) RETURNING id`

		err = tx.QueryRowContext(ctx, itemQuery,
			item.CreatedAt,
			order.ID,
			item.Name,
			item.Quantity,
			item.Price,
		).Scan(&item.ID)
		if err != nil {
			return "", err
		}
	}

	statusLog := &models.OrderStatusLog{
		OrderID:   order.ID,
		Status:    order.Status,
		ChangedBy: order.ProcessedBy,
		Notes:     "Order created",
	}

	err = o.statusLogRepo.SaveWithTx(ctx, tx, statusLog)
	if err != nil {
		return "", err
	}

	if err := tx.Commit(); err != nil {
		return "", err
	}

	return orderNumber, nil
}

func (o *OrderRepository) GetAvailableTable(ctx context.Context) int {
	occupiedTables := make(map[int]bool)
	query := `SELECT table_number FROM orders WHERE type = 'Dine-In' AND status IN ('Pending', 'In-Progress')`
	rows, err := o.db.GetConn().QueryContext(ctx, query)
	if err != nil {
		return -1
	}
	defer rows.Close()

	for rows.Next() {
		var tableNumber int
		if err := rows.Scan(&tableNumber); err != nil {
			return -1
		}
		occupiedTables[tableNumber] = true
	}

	for i := 1; i <= models.MaxTableNumber; i++ {
		if !occupiedTables[i] {
			return i
		}
	}

	return -1
}

func (o *OrderRepository) getNextOrderNumber(ctx context.Context, day time.Time) (int, error) {
	var count int
	query := `SELECT COUNT(*) FROM orders WHERE created_at::date = $1::date`
	if err := o.db.GetConn().QueryRowContext(ctx, query, day.Format("2006-01-02")).Scan(&count); err != nil {
		return 0, err
	}
	return count + 1, nil
}
