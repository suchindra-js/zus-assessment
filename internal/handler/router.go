package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"zus-assessment/internal/queue"
	"zus-assessment/internal/repository"
	"zus-assessment/internal/service"
)

func NewRouter(pool *pgxpool.Pool, queueClient *queue.Client) *gin.Engine {
	menuRepo := repository.NewMenuRepository(pool)
	menuService := service.NewMenuService(menuRepo)
	menuHandler := NewMenuHandler(menuService)

	orderRepo := repository.NewOrderRepository(pool)
	orderService := service.NewOrderService(orderRepo, menuRepo, queueClient)
	orderHandler := NewOrderHandler(orderService)

	r := gin.Default()

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	r.GET("/menu", menuHandler.GetMenu)
	r.GET("/menu/items/:id", menuHandler.GetMenuItemByID)
	r.PATCH("/menu/items/:id", menuHandler.PatchMenuItemByID)

	r.GET("/orders/:id", orderHandler.GetOrderByID)
	r.POST("/orders", orderHandler.CreateOrder)
	r.PATCH("/orders/:id/status", orderHandler.PatchOrderStatusByID)

	return r
}
