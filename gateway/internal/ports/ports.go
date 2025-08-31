package ports

import "context"

type OrdersServiceRepository interface {
	GetOrder(ctx context.Context, orderID string) ([]byte, error)
}
