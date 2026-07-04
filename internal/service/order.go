package service

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	"zus-assessment/internal/models"
	"zus-assessment/internal/queue"
	"zus-assessment/internal/repository"
)

var (
	ErrMenuItemNotFound    = errors.New("menu item not found")
	ErrMenuItemUnavailable = errors.New("menu item unavailable")
)

type CreateOrderItemInput struct {
	MenuItemID uuid.UUID
	Quantity   int
}

type OrderItemView struct {
	ID             uuid.UUID `json:"id"`
	OrderID        uuid.UUID `json:"order_id"`
	MenuItemID     uuid.UUID `json:"menu_item_id"`
	Quantity       int       `json:"quantity"`
	UnitPriceCents int       `json:"unit_price_cents"`
	LineTotalCents int       `json:"line_total_cents"`
}

type OrderView struct {
	ID         uuid.UUID          `json:"id"`
	Status     models.OrderStatus `json:"status"`
	TotalCents int                `json:"total_cents"`
	OrderItems []OrderItemView    `json:"order_items"`
	CreatedAt  time.Time          `json:"created_at"`
	UpdatedAt  time.Time          `json:"updated_at"`
}

type OrderService struct {
	repo     *repository.OrderRepository
	menuRepo *repository.MenuRepository
	queue    *queue.Client
}

func NewOrderService(repo *repository.OrderRepository, menuRepo *repository.MenuRepository, queueClient *queue.Client) *OrderService {
	return &OrderService{
		repo:     repo,
		menuRepo: menuRepo,
		queue:    queueClient,
	}
}

func (s *OrderService) GetOrderByID(ctx context.Context, id uuid.UUID) (OrderView, error) {
	order, err := s.repo.GetOrderByID(ctx, id)
	if err != nil {
		return OrderView{}, err
	}

	items := make([]OrderItemView, 0, len(order.Items))
	for _, item := range order.Items {
		items = append(items, OrderItemView{
			ID:             item.ID,
			OrderID:        item.OrderID,
			MenuItemID:     item.MenuItemID,
			Quantity:       item.Quantity,
			UnitPriceCents: item.UnitPriceCents,
			LineTotalCents: item.LineTotalCents,
		})
	}

	return OrderView{
		ID:         order.ID,
		Status:     order.Status,
		TotalCents: order.TotalCents,
		OrderItems: items,
		CreatedAt:  order.CreatedAt,
		UpdatedAt:  order.UpdatedAt,
	}, nil
}

func (s *OrderService) CreateOrder(ctx context.Context, items []CreateOrderItemInput) error {
	ids := make([]uuid.UUID, 0, len(items))
	for _, item := range items {
		ids = append(ids, item.MenuItemID)
	}

	menuItems, err := s.menuRepo.GetMenuItemsByIDs(ctx, ids)
	if err != nil {
		return err
	}

	createItems := make([]repository.CreateOrderItemInput, 0, len(items))
	queueItems := make([]queue.OrderPlacedItem, 0, len(items))
	totalCents := 0

	for _, item := range items {
		menuItem, ok := menuItems[item.MenuItemID]
		if !ok {
			return ErrMenuItemNotFound
		}
		if !menuItem.IsActive || !menuItem.IsAvailable {
			return ErrMenuItemUnavailable
		}

		lineTotal := menuItem.PriceCents * item.Quantity
		totalCents += lineTotal

		createItems = append(createItems, repository.CreateOrderItemInput{
			MenuItemID:     item.MenuItemID,
			Quantity:       item.Quantity,
			UnitPriceCents: menuItem.PriceCents,
			LineTotalCents: lineTotal,
		})
		queueItems = append(queueItems, queue.OrderPlacedItem{
			Name:     menuItem.Name,
			Quantity: item.Quantity,
		})
	}

	orderID, createdAt, err := s.repo.CreateOrder(ctx, totalCents, createItems)
	if err != nil {
		return err
	}

	_, err = s.queue.EnqueueOrderPlaced(ctx, queue.OrderPlacedPayload{
		OrderID:   orderID.String(),
		Status:    string(models.OrderStatusReceived),
		CreatedAt: createdAt,
		Items:     queueItems,
	})
	if err != nil {
		return err
	}

	return nil
}

func (s *OrderService) PatchOrderStatusByID(ctx context.Context, id uuid.UUID, status string) error {
	nextStatus, err := models.ParseOrderStatus(status)
	if err != nil {
		return err
	}

	err = s.repo.UpdateOrderStatus(ctx, id, nextStatus)
	if err != nil {
		return err
	}

	return nil
}
