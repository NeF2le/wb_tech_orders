package service

import (
	"context"
	"encoding/json"
	"github.com/NeF2le/wb_tech_orders/common/models"
	"github.com/NeF2le/wb_tech_orders/orders_service/internal/ports"
)

type OrderService struct {
	storage ports.StorageRepository
	cache   ports.CacheRepository
}

func NewOrderService(storage ports.StorageRepository, cache ports.CacheRepository) *OrderService {
	return &OrderService{storage: storage, cache: cache}
}

func (o *OrderService) GetOrder(ctx context.Context, orderID string) ([]byte, error) {
	var err error
	var order *models.Order

	order, err = o.cache.GetOrder(ctx, orderID)
	if err != nil {
		return nil, err
	}

	if order != nil {
		orderJSON, err := json.Marshal(&order)
		if err != nil {
			return nil, err
		}
		return orderJSON, nil
	}

	order, err = o.storage.GetOrder(ctx, orderID)
	if err != nil {
		return nil, err
	}

	orderJSON, err := json.Marshal(&order)
	if err != nil {
		return nil, err
	}

	err = o.cache.SaveOrder(ctx, order.OrderUID, orderJSON)
	if err != nil {
		return nil, err
	}

	return orderJSON, nil
}

func (o *OrderService) PrewarmOrdersToCache(ctx context.Context) error {
	orders, err := o.storage.GetOrders(ctx)
	if err != nil {
		return err
	}

	if err = o.cache.PrewarmOrders(ctx, orders); err != nil {
		return err
	}

	return nil
}

func (o *OrderService) ClearOrdersFromCache(ctx context.Context) error {
	if err := o.cache.ClearOrders(ctx); err != nil {
		return err
	}
	return nil
}
