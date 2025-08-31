package ports

import (
	"context"
	"github.com/NeF2le/wb_tech_orders/common/models"
)

type StorageRepository interface {
	CreateOrder(ctx context.Context, order *models.Order) (string, error)
}
