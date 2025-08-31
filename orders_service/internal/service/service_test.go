package service

import (
	"context"
	"encoding/json"
	"errors"
	errs "github.com/NeF2le/wb_tech_orders/common/errors"
	"github.com/NeF2le/wb_tech_orders/common/models"
	"github.com/NeF2le/wb_tech_orders/orders_service/internal/ports/mocks"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"testing"
)

func TestOrderService_GetOrder(t *testing.T) {
	tests := []struct {
		name         string
		orderID      string
		setupCache   func(cache *mocks.CacheRepository)
		setupStorage func(storage *mocks.StorageRepository)
		expectErr    bool
		wantOrder    *models.Order
		expectIsErr  error
	}{
		{
			name:    "cache hit",
			orderID: "order-1",
			setupCache: func(cache *mocks.CacheRepository) {
				cache.
					On("GetOrder", mock.Anything, "order-1").
					Return(&models.Order{OrderUID: "order-1"}, nil).
					Once()
			},
			setupStorage: func(storage *mocks.StorageRepository) {},
			wantOrder:    &models.Order{OrderUID: "order-1"},
			expectErr:    false,
		},
		{
			name:    "cache miss -> storage hit -> save to cache",
			orderID: "order-2",
			setupCache: func(cache *mocks.CacheRepository) {
				cache.On("GetOrder", mock.Anything, "order-2").Return(nil, nil).Once()
				cache.
					On("SaveOrder", mock.Anything, "order-2", mock.Anything).
					Return(nil).
					Run(func(args mock.Arguments) {
						payload := args.Get(2).([]byte)
						var order models.Order
						if err := json.Unmarshal(payload, &order); err != nil {
							t.Errorf("failed to unmarshal order: %v", err)
						}
						if order.OrderUID != "order-2" {
							t.Errorf("saved order UID mismatch")
						}
					}).
					Once()
			},
			setupStorage: func(storage *mocks.StorageRepository) {
				storage.
					On("GetOrder", mock.Anything, "order-2").
					Return(&models.Order{OrderUID: "order-2"}, nil).
					Once()
			},
			wantOrder: &models.Order{OrderUID: "order-2"},
			expectErr: false,
		},
		{
			name:    "order not found",
			orderID: "order-3",
			setupCache: func(cache *mocks.CacheRepository) {
				cache.On("GetOrder", mock.Anything, "order-3").Return(nil, nil).Once()
			},
			setupStorage: func(storage *mocks.StorageRepository) {
				storage.On("GetOrder", mock.Anything, "order-3").Return(nil, nil).Once()
			},
			wantOrder:   nil,
			expectErr:   true,
			expectIsErr: errs.ErrOrderNotFound,
		},
		{
			name:    "cache GetOrder error",
			orderID: "order-4",
			setupCache: func(cache *mocks.CacheRepository) {
				cache.On("GetOrder", mock.Anything, "order-4").Return(nil, errors.New("cache error")).Once()
			},
			setupStorage: func(storage *mocks.StorageRepository) {},
			wantOrder:    nil,
			expectErr:    true,
		},
		{
			name:    "storage GetOrder error",
			orderID: "order-5",
			setupCache: func(cache *mocks.CacheRepository) {
				cache.On("GetOrder", mock.Anything, "order-5").Return(nil, nil).Once()
			},
			setupStorage: func(storage *mocks.StorageRepository) {
				storage.On("GetOrder", mock.Anything, "order-5").Return(nil, errors.New("storage error")).Once()
			},
			wantOrder: nil,
			expectErr: true,
		},
		{
			name:    "cache SaveOrder error",
			orderID: "order-6",
			setupCache: func(cache *mocks.CacheRepository) {
				cache.On("GetOrder", mock.Anything, "order-6").Return(nil, nil).Once()
				cache.On("SaveOrder", mock.Anything, "order-6", mock.Anything).Return(errors.New("cache error")).Once()
			},
			setupStorage: func(storage *mocks.StorageRepository) {
				storage.On("GetOrder", mock.Anything, "order-6").Return(&models.Order{OrderUID: "order-6"}, nil).Once()
			},
			wantOrder: nil,
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()

			cacheMock := &mocks.CacheRepository{}
			storageMock := &mocks.StorageRepository{}

			if tt.setupCache != nil {
				tt.setupCache(cacheMock)
			}
			if tt.setupStorage != nil {
				tt.setupStorage(storageMock)
			}

			orderService := NewOrderService(storageMock, cacheMock)
			gotBytes, err := orderService.GetOrder(ctx, tt.orderID)

			if tt.expectErr {
				assert.Error(t, err)
				if tt.expectIsErr != nil {
					assert.Equal(t, tt.expectIsErr, err)
				}
				assert.Nil(t, gotBytes)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, gotBytes)

				var gotOrder models.Order
				assert.NoError(t, json.Unmarshal(gotBytes, &gotOrder))
				assert.Equal(t, *tt.wantOrder, gotOrder)
			}

			cacheMock.AssertExpectations(t)
			storageMock.AssertExpectations(t)
		})
	}
}
