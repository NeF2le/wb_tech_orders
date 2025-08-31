package handlers

import (
	"errors"
	errs "github.com/NeF2le/wb_tech_orders/common/errors"
	"github.com/NeF2le/wb_tech_orders/common/logger"
	"github.com/NeF2le/wb_tech_orders/orders_service/internal/ports"
	"github.com/gin-gonic/gin"
	"log/slog"
	"net/http"
	"regexp"
)

const (
	maxOrderIDLength = 128
)

var orderIDRegexp = regexp.MustCompile("^[a-zA-Z0-9-_]+$")

type OrdersServiceHandler struct {
	ordersService ports.OrdersUseCase
}

func NewOrdersServiceHandler(ordersService ports.OrdersUseCase) *OrdersServiceHandler {
	return &OrdersServiceHandler{ordersService: ordersService}
}

func (h *OrdersServiceHandler) GetOrder(c *gin.Context) {
	ctx := c.Request.Context()

	orderID := c.Param("order_uid")
	if orderID == "" {
		logger.GetLoggerFromCtx(ctx).Warn(ctx, "order_uid is empty")
		c.JSON(http.StatusBadRequest, gin.H{"error": "order id is required"})
		return
	}

	if len(orderID) > maxOrderIDLength {
		logger.GetLoggerFromCtx(ctx).Warn(ctx, "order_uid is too long",
			slog.String("order_id", orderID))
		c.JSON(http.StatusBadRequest, gin.H{"error": "order id is too long"})
		return
	}
	if !orderIDRegexp.MatchString(orderID) {
		logger.GetLoggerFromCtx(ctx).Warn(ctx, "order_uid is invalid",
			slog.String("order_id", orderID))
		c.JSON(http.StatusBadRequest, gin.H{"error": "order id is invalid"})
		return
	}

	order, err := h.ordersService.GetOrder(ctx, orderID)
	if err != nil {
		if errors.Is(err, errs.ErrOrderNotFound) {
			logger.GetLoggerFromCtx(ctx).Warn(ctx, "order not found",
				slog.String("order_id", orderID))
			c.JSON(http.StatusNotFound, gin.H{"error": "order not found"})
			return
		}
		logger.GetLoggerFromCtx(ctx).Error(ctx, "GetOrder error",
			slog.String("order_id", orderID),
			logger.Err(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	logger.GetLoggerFromCtx(ctx).Info(ctx, "GetOrder success",
		slog.String("order_id", orderID))
	c.Data(http.StatusOK, "application/json", order)
	return
}
