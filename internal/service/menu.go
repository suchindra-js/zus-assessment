package service

import (
	"context"

	"github.com/google/uuid"

	"zus-assessment/internal/repository"
)

type MenuItemView struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	PriceCents  int       `json:"price_cents"`
	IsAvailable bool      `json:"is_available"`
}

type MenuCategoryView struct {
	ID    uuid.UUID      `json:"id"`
	Name  string         `json:"name"`
	Items []MenuItemView `json:"items"`
}

type Menu struct {
	Categories []MenuCategoryView `json:"categories"`
}

type MenuService struct {
	repo *repository.MenuRepository
}

func NewMenuService(repo *repository.MenuRepository) *MenuService {
	return &MenuService{repo: repo}
}

func (s *MenuService) GetMenu(ctx context.Context) (Menu, error) {
	rows, err := s.repo.ListActiveMenuRows(ctx)
	if err != nil {
		return Menu{}, err
	}

	return Menu{Categories: groupMenuRows(rows)}, nil
}

func groupMenuRows(rows []repository.ActiveMenuRow) []MenuCategoryView {
	categories := make([]MenuCategoryView, 0)

	for _, row := range rows {
		item := MenuItemView{
			ID:          row.Item.ID,
			Name:        row.Item.Name,
			Description: row.Item.Description,
			PriceCents:  row.Item.PriceCents,
			IsAvailable: row.Item.IsAvailable,
		}

		lastCategory := len(categories) - 1

		if len(categories) == 0 || categories[lastCategory].ID != row.CategoryID {
			categories = append(categories, MenuCategoryView{ID: row.CategoryID, Name: row.CategoryName, Items: []MenuItemView{item}})
			continue
		}

		categories[lastCategory].Items = append(categories[lastCategory].Items, item)

	}

	return categories
}

type MenuItemDetailView struct {
	ID           uuid.UUID `json:"id"`
	CategoryID   uuid.UUID `json:"category_id"`
	CategoryName string    `json:"category_name"`
	Name         string    `json:"name"`
	Description  string    `json:"description"`
	PriceCents   int       `json:"price_cents"`
	IsActive     bool      `json:"is_active"`
	IsAvailable  bool      `json:"is_available"`
}

func (s *MenuService) GetMenuItemByID(ctx context.Context, id uuid.UUID) (MenuItemDetailView, error) {
	item, err := s.repo.GetMenuItemByID(ctx, id)
	if err != nil {
		return MenuItemDetailView{}, err
	}

	return MenuItemDetailView{
		ID:           item.ID,
		CategoryID:   item.CategoryID,
		CategoryName: item.CategoryName,
		Name:         item.Name,
		Description:  item.Description,
		PriceCents:   item.PriceCents,
		IsActive:     item.IsActive,
		IsAvailable:  item.IsAvailable,
	}, nil
}

func (s *MenuService) PatchMenuItemByID(ctx context.Context, id uuid.UUID, isAvailable bool) error {
	err := s.repo.UpdateMenuItemAvailability(ctx, id, isAvailable)
	if err != nil {
		return err
	}

	return nil
}
