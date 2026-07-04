package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"zus-assessment/internal/models"
)

type OrderRepository struct {
	pool *pgxpool.Pool
}

func NewOrderRepository(pool *pgxpool.Pool) *OrderRepository {
	return &OrderRepository{pool: pool}
}

type OrderItemRow struct {
	ID             uuid.UUID
	OrderID        uuid.UUID
	MenuItemID     uuid.UUID
	Quantity       int
	UnitPriceCents int
	LineTotalCents int
}

type OrderWithItems struct {
	ID         uuid.UUID
	Status     models.OrderStatus
	TotalCents int
	Items      []OrderItemRow
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

func (r *OrderRepository) GetOrderByID(ctx context.Context, id uuid.UUID) (OrderWithItems, error) {
	var order OrderWithItems
	err := r.pool.QueryRow(ctx, `
		SELECT id, status, total_cents, created_at, updated_at
		FROM orders
		WHERE id = $1`, id).Scan(
		&order.ID,
		&order.Status,
		&order.TotalCents,
		&order.CreatedAt,
		&order.UpdatedAt,
	)
	if err == pgx.ErrNoRows {
		return OrderWithItems{}, ErrNotFound
	}
	if err != nil {
		return OrderWithItems{}, fmt.Errorf("get order: %w", err)
	}

	rows, err := r.pool.Query(ctx, `
		SELECT id, order_id, menu_item_id, quantity, unit_price_cents, line_total_cents
		FROM order_items
		WHERE order_id = $1
		ORDER BY id`, id)
	if err != nil {
		return OrderWithItems{}, fmt.Errorf("list order items: %w", err)
	}
	defer rows.Close()

	order.Items = make([]OrderItemRow, 0)
	for rows.Next() {
		var item OrderItemRow
		if err := rows.Scan(
			&item.ID,
			&item.OrderID,
			&item.MenuItemID,
			&item.Quantity,
			&item.UnitPriceCents,
			&item.LineTotalCents,
		); err != nil {
			return OrderWithItems{}, fmt.Errorf("scan order item: %w", err)
		}
		order.Items = append(order.Items, item)
	}
	if err := rows.Err(); err != nil {
		return OrderWithItems{}, fmt.Errorf("list order items: %w", err)
	}

	return order, nil
}

func (r *OrderRepository) UpdateOrderStatus(ctx context.Context, id uuid.UUID, status models.OrderStatus) error {
	var returnedID uuid.UUID
	err := r.pool.QueryRow(ctx, `
		UPDATE orders
		SET status = $2
		WHERE id = $1
		RETURNING id`, id, status).Scan(&returnedID)
	if err == pgx.ErrNoRows {
		return ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("update order status: %w", err)
	}

	return nil
}

type CreateOrderItemInput struct {
	MenuItemID     uuid.UUID
	Quantity       int
	UnitPriceCents int
	LineTotalCents int
}

func (r *OrderRepository) CreateOrder(ctx context.Context, totalCents int, items []CreateOrderItemInput) (uuid.UUID, time.Time, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return uuid.Nil, time.Time{}, fmt.Errorf("begin create order tx: %w", err)
	}
	defer tx.Rollback(ctx)

	var orderID uuid.UUID
	var createdAt time.Time
	err = tx.QueryRow(ctx, `
		INSERT INTO orders (status, total_cents)
		VALUES ($1, $2)
		RETURNING id, created_at`, models.OrderStatusReceived, totalCents).Scan(&orderID, &createdAt)
	if err != nil {
		return uuid.Nil, time.Time{}, fmt.Errorf("insert order: %w", err)
	}

	for _, item := range items {
		_, err = tx.Exec(ctx, `
			INSERT INTO order_items (order_id, menu_item_id, quantity, unit_price_cents, line_total_cents)
			VALUES ($1, $2, $3, $4, $5)`,
			orderID, item.MenuItemID, item.Quantity, item.UnitPriceCents, item.LineTotalCents,
		)
		if err != nil {
			return uuid.Nil, time.Time{}, fmt.Errorf("insert order item: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return uuid.Nil, time.Time{}, fmt.Errorf("commit create order tx: %w", err)
	}

	return orderID, createdAt, nil
}
