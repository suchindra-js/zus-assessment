package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"zus-assessment/internal/repository"
	"zus-assessment/internal/service"
)

type OrderHandler struct {
	orderService *service.OrderService
}

func NewOrderHandler(orderService *service.OrderService) *OrderHandler {
	return &OrderHandler{orderService: orderService}
}

func (oh *OrderHandler) GetOrderByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid order id"})
		return
	}

	order, err := oh.orderService.GetOrderByID(c.Request.Context(), id)
	if errors.Is(err, repository.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "order not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load order"})
		return
	}

	c.JSON(http.StatusOK, order)
}

type CreateOrderItemRequestBody struct {
	MenuItemID uuid.UUID `json:"menu_item_id" binding:"required"`
	Quantity   int       `json:"quantity" binding:"required,min=1"`
}

type CreateOrderRequestBody struct {
	Items []CreateOrderItemRequestBody `json:"items" binding:"required,min=1,dive"`
}

func (oh *OrderHandler) CreateOrder(c *gin.Context) {
	var body CreateOrderRequestBody
	err := c.ShouldBindBodyWithJSON(&body)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	items := make([]service.CreateOrderItemInput, 0, len(body.Items))
	for _, item := range body.Items {
		items = append(items, service.CreateOrderItemInput{
			MenuItemID: item.MenuItemID,
			Quantity:   item.Quantity,
		})
	}

	err = oh.orderService.CreateOrder(c.Request.Context(), items)
	if errors.Is(err, service.ErrMenuItemNotFound) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "menu item not found"})
		return
	}
	if errors.Is(err, service.ErrMenuItemUnavailable) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "menu item unavailable"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to place order"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"success": "order received"})
}

type PatchOrderStatusByIDRequestBody struct {
	Status string `json:"status" binding:"required"`
}

func (oh *OrderHandler) PatchOrderStatusByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid order id"})
		return
	}

	var body PatchOrderStatusByIDRequestBody
	err = c.ShouldBindBodyWithJSON(&body)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err = oh.orderService.PatchOrderStatusByID(c.Request.Context(), id, body.Status)
	if errors.Is(err, repository.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "order not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update order status"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": "order status updated"})
}
