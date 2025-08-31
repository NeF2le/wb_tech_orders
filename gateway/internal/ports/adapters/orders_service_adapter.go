package adapters

import (
	"context"
	"fmt"
	errs "github.com/NeF2le/wb_tech_orders/common/errors"
	"io"
	"net/http"
	"time"
)

type OrdersServiceAdapterHTTP struct {
	httpClient *http.Client
	address    string
}

func NewOrdersServiceAdapterHTTP(protocol, hostName, port string, timeout time.Duration) *OrdersServiceAdapterHTTP {
	return &OrdersServiceAdapterHTTP{
		address:    fmt.Sprintf("%s://%s:%s", protocol, hostName, port),
		httpClient: &http.Client{Timeout: timeout},
	}
}

func (o *OrdersServiceAdapterHTTP) GetOrder(ctx context.Context, orderID string) ([]byte, error) {
	var err error

	url := fmt.Sprintf("%s/order/%s", o.address, orderID)
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("error creating HTTP order request: %w", err)
	}

	resp, err := o.httpClient.Do(request)
	if err != nil {
		return nil, fmt.Errorf("error executing HTTP order request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, errs.ErrOrderNotFound
	} else if resp.StatusCode == http.StatusBadRequest {
		return nil, errs.ErrInvalidOrderID
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("error executing HTTP order request, status code: %d", resp.StatusCode)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("error reading HTTP order response: %w", err)
	}
	return data, nil
}
