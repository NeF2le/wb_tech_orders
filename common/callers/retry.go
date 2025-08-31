package callers

import (
	"context"
	"errors"
	errs "github.com/NeF2le/wb_tech_orders/common/errors"
	"github.com/NeF2le/wb_tech_orders/common/logger"
	"log/slog"
	"time"
)

func Retry(operation func() error, maxRetries uint8, baseDelay time.Duration) error {
	var err error

	ctx := logger.New(context.Background())

	for n := uint8(0); n < maxRetries; n++ {
		if n > 0 {
			time.Sleep(baseDelay * time.Duration(1<<n))
		}

		logger.GetLoggerFromCtx(ctx).Info(ctx,
			"trying to perform operation",
			slog.Uint64("attempt", uint64(n)))

		err = operation()
		if err == nil {
			return nil
		} else {
			if errors.Is(err, errs.ErrOrderNotFound) {
				break
			} else if errors.Is(err, errs.ErrInvalidOrderID) {
				break
			}
		}
	}
	return err
}
