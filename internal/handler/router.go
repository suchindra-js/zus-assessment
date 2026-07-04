package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"zus-assessment/internal/repository"
	"zus-assessment/internal/service"
)

func NewRouter(pool *pgxpool.Pool) *gin.Engine {
	menuRepo := repository.NewMenuRepository(pool)
	menuService := service.NewMenuService(menuRepo)
	menuHandler := NewMenuHandler(menuService)

	r := gin.Default()

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	r.GET("/menu", menuHandler.GetMenu)
	r.GET("/menu/items/:id", menuHandler.GetMenuItemByID)

	return r
}
