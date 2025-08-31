package handlers

import (
	"errors"
	errs "github.com/NeF2le/wb_tech_orders/common/errors"
	"github.com/NeF2le/wb_tech_orders/common/logger"
	"github.com/NeF2le/wb_tech_orders/gateway/internal/services"
	"github.com/gin-gonic/gin"
	"log/slog"
	"net/http"
)

type OrdersServiceHandler struct {
	ordersService *services.OrdersService
}

func NewOrdersServiceHandler(ordersService *services.OrdersService) *OrdersServiceHandler {
	return &OrdersServiceHandler{ordersService: ordersService}
}

func (h *OrdersServiceHandler) GetOrder(c *gin.Context) {
	ctx := c.Request.Context()

	var orderID string
	orderID = c.Param("order_uid")
	if len(orderID) == 0 {
		logger.GetLoggerFromCtx(ctx).Warn(ctx, "missing order_uid")
		c.JSON(http.StatusBadRequest, gin.H{"error": "order id is required"})
		return
	}

	response, err := h.ordersService.GetOrder(ctx, orderID)
	if err != nil {
		if errors.Is(err, errs.ErrOrderNotFound) {
			logger.GetLoggerFromCtx(ctx).Warn(ctx, "order not found",
				slog.String("order_id", orderID))
			c.JSON(http.StatusNotFound, gin.H{"error": "order not found"})
			return
		} else if errors.Is(err, errs.ErrInvalidOrderID) {
			logger.GetLoggerFromCtx(ctx).Warn(ctx, "invalid order id",
				slog.String("order_id", orderID))
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid order id"})
			return
		}
		logger.GetLoggerFromCtx(ctx).Error(ctx, "upstream order_service error",
			slog.String("order_id", orderID),
			logger.Err(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	logger.GetLoggerFromCtx(ctx).Info(ctx, "get order success",
		slog.String("order_id", orderID))
	c.Data(http.StatusOK, "application/json", response)
	return
}
