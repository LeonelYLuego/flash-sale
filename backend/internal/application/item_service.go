package application

import (
	"context"

	"github.com/flash-sale/backend/internal/domain"
)

type ItemService struct {
	repo domain.ItemRepository
}

func NewItemService(repo domain.ItemRepository) *ItemService {
	return &ItemService{repo: repo}
}

func (s *ItemService) ListItems(ctx context.Context) ([]*domain.Item, error) {
	return s.repo.ListAll(ctx)
}
