package ports

import (
	"context"
	"github.com/NeF2le/wb_tech_orders/common/models"
)

type StorageRepository interface {
	GetOrder(ctx context.Context, orderID string) (*models.Order, error)
	GetOrders(ctx context.Context) ([]*models.Order, error)
}

type CacheRepository interface {
	SaveOrder(ctx context.Context, orderID string, payload []byte) error
	GetOrder(ctx context.Context, orderID string) (*models.Order, error)
	PrewarmOrders(ctx context.Context, orders []*models.Order) error
	ClearOrders(ctx context.Context) error
}

type OrdersUseCase interface {
	GetOrder(ctx context.Context, orderID string) ([]byte, error)
}
