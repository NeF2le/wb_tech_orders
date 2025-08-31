package services

import (
	"context"
	"fmt"
	"github.com/NeF2le/wb_tech_orders/common/callers"
	"github.com/NeF2le/wb_tech_orders/gateway/internal/ports"
	"time"
)

type OrdersService struct {
	ordersServiceRepo ports.OrdersServiceRepository
	maxRetries        uint8
	baseDelay         time.Duration
}

func NewOrdersService(ordersServicerRepo ports.OrdersServiceRepository, maxRetries uint8, baseDelay time.Duration) *OrdersService {
	return &OrdersService{
		ordersServiceRepo: ordersServicerRepo,
		maxRetries:        maxRetries,
		baseDelay:         baseDelay,
	}
}

func (o *OrdersService) GetOrder(ctx context.Context, orderID string) ([]byte, error) {
	var result []byte

	err := callers.Retry(func() error {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		resp, err := o.ordersServiceRepo.GetOrder(ctx, orderID)
		if err != nil {
			return fmt.Errorf("error in retry GetOrder caller: %w", err)
		}
		result = resp
		return nil
	}, o.maxRetries, o.baseDelay)

	if err != nil {
		return nil, fmt.Errorf("could not get order: %w", err)
	}

	return result, nil
}
