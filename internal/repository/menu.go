package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type MenuRepository struct {
	pool *pgxpool.Pool
}

func NewMenuRepository(pool *pgxpool.Pool) *MenuRepository {
	return &MenuRepository{pool: pool}
}

type ActiveMenuItem struct {
	ID          uuid.UUID
	Name        string
	Description string
	PriceCents  int
	IsAvailable bool
}

type ActiveMenuRow struct {
	CategoryID   uuid.UUID
	CategoryName string
	Item         ActiveMenuItem
}

func (r *MenuRepository) ListActiveMenuRows(ctx context.Context) ([]ActiveMenuRow, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT c.id, c.name, m.id, m.name, m.description, m.price_cents, m.is_available
		FROM categories c
		JOIN menu_items m ON m.category_id = c.id
		WHERE m.is_active = TRUE
		ORDER BY c.name`)
	if err != nil {
		return nil, fmt.Errorf("list active menu rows: %w", err)
	}
	defer rows.Close()

	var result []ActiveMenuRow
	for rows.Next() {
		var row ActiveMenuRow
		if err := rows.Scan(&row.CategoryID, &row.CategoryName,
			&row.Item.ID, &row.Item.Name, &row.Item.Description, &row.Item.PriceCents, &row.Item.IsAvailable,
		); err != nil {
			return nil, fmt.Errorf("scan active menu row: %w", err)
		}
		result = append(result, row)
	}

	return result, rows.Err()
}

type MenuItemWithCategory struct {
	ID           uuid.UUID
	CategoryID   uuid.UUID
	CategoryName string
	Name         string
	Description  string
	PriceCents   int
	IsActive     bool
	IsAvailable  bool
}

func (r *MenuRepository) GetMenuItemByID(ctx context.Context, id uuid.UUID) (MenuItemWithCategory, error) {
	var item MenuItemWithCategory
	err := r.pool.QueryRow(ctx, `
		SELECT
			m.id,
			c.id,
			c.name,
			m.name,
			m.description,
			m.price_cents,
			m.is_active,
			m.is_available
		FROM menu_items m
		JOIN categories c ON m.category_id = c.id
		WHERE m.id = $1`, id).Scan(
		&item.ID,
		&item.CategoryID,
		&item.CategoryName,
		&item.Name,
		&item.Description,
		&item.PriceCents,
		&item.IsActive,
		&item.IsAvailable,
	)
	if err == pgx.ErrNoRows {
		return MenuItemWithCategory{}, ErrNotFound
	}
	if err != nil {
		return MenuItemWithCategory{}, fmt.Errorf("get menu item: %w", err)
	}

	return item, nil
}

func (r *MenuRepository) GetMenuItemsByIDs(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]MenuItemWithCategory, error) {
	items := make(map[uuid.UUID]MenuItemWithCategory, len(ids))
	if len(ids) == 0 {
		return items, nil
	}

	rows, err := r.pool.Query(ctx, `
		SELECT
			m.id,
			c.id,
			c.name,
			m.name,
			m.description,
			m.price_cents,
			m.is_active,
			m.is_available
		FROM menu_items m
		JOIN categories c ON m.category_id = c.id
		WHERE m.id = ANY($1)`, ids)
	if err != nil {
		return nil, fmt.Errorf("get menu items by ids: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var item MenuItemWithCategory
		if err := rows.Scan(
			&item.ID,
			&item.CategoryID,
			&item.CategoryName,
			&item.Name,
			&item.Description,
			&item.PriceCents,
			&item.IsActive,
			&item.IsAvailable,
		); err != nil {
			return nil, fmt.Errorf("scan menu item: %w", err)
		}
		items[item.ID] = item
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get menu items by ids: %w", err)
	}

	return items, nil
}

func (r *MenuRepository) UpdateMenuItemAvailability(ctx context.Context, id uuid.UUID, isAvailable bool) error {
	var returnedID uuid.UUID
	err := r.pool.QueryRow(ctx, `UPDATE menu_items SET is_available = $2 WHERE id = $1 RETURNING id`, id, isAvailable).Scan(&returnedID)
	if err == pgx.ErrNoRows {
		return ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("update menu item availability: %w", err)
	}

	return nil
}
