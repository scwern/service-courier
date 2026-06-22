package order

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"service-courier/internal/model"

	"github.com/prometheus/client_golang/prometheus"
)

const (
	ordersPath = "/public/api/v1/orders"
	orderPath  = "/public/api/v1/order"

	maxAttempts = 3
	baseDelay   = 150 * time.Millisecond
)

var gatewayRetriesTotal = prometheus.NewCounterVec(
	prometheus.CounterOpts{
		Name: "gateway_retries_total",
		Help: "Total number of retries when calling external services",
	},
	[]string{"service", "reason"},
)

func init() {
	prometheus.MustRegister(gatewayRetriesTotal)
}

type Gateway struct {
	client  *http.Client
	baseURL string
}

func NewGateway(baseURL string) *Gateway {
	return &Gateway{
		client:  http.DefaultClient,
		baseURL: strings.TrimRight(baseURL, "/"),
	}
}

func (g *Gateway) GetOrders(ctx context.Context, from time.Time) ([]model.Order, error) {
	requestURL, err := url.JoinPath(g.baseURL, ordersPath)
	if err != nil {
		return nil, err
	}

	values := url.Values{}
	values.Set("from", from.UTC().Format(time.RFC3339Nano))

	requestURL = requestURL + "?" + values.Encode()

	resp, err := g.doRequestWithRetry(ctx, requestURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("get orders: unexpected status %d", resp.StatusCode)
	}

	var orders []model.Order
	if err := json.NewDecoder(resp.Body).Decode(&orders); err != nil {
		return nil, err
	}

	return orders, nil
}

func (g *Gateway) GetOrder(ctx context.Context, orderID string) (model.Order, error) {
	requestURL, err := url.JoinPath(g.baseURL, orderPath, orderID)
	if err != nil {
		return model.Order{}, err
	}

	resp, err := g.doRequestWithRetry(ctx, requestURL)
	if err != nil {
		return model.Order{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return model.Order{}, fmt.Errorf("get order: unexpected status %d", resp.StatusCode)
	}

	var order model.Order
	if err := json.NewDecoder(resp.Body).Decode(&order); err != nil {
		return model.Order{}, err
	}
	return order, nil
}

func (g *Gateway) doRequestWithRetry(
	ctx context.Context,
	requestURL string,
) (*http.Response, error) {
	var lastErr error

	for attempt := 1; attempt <= maxAttempts; attempt++ {
		req, err := http.NewRequestWithContext(
			ctx,
			http.MethodGet,
			requestURL,
			nil,
		)
		if err != nil {
			return nil, err
		}

		req.Header.Set("Accept", "application/json")

		resp, err := g.client.Do(req)
		if err != nil && ctx.Err() != nil {
			return nil, ctx.Err()
		}

		if err == nil && !shouldRetry(resp.StatusCode) {
			return resp, nil
		}
		if err != nil {
			lastErr = err
		} else {
			lastErr = fmt.Errorf("temporary gateway status: %d", resp.StatusCode)
			resp.Body.Close()
		}

		if attempt == maxAttempts {
			break
		}

		delay := baseDelay
		if err := waitForRetry(ctx, delay); err != nil {
			return nil, err
		}

		gatewayRetriesTotal.WithLabelValues(
			"service-order",
			retryReason(err, resp),
		).Inc()
	}

	return nil, fmt.Errorf(
		"service-order request failed after %d attempts: %w",
		maxAttempts,
		lastErr,
	)
}

func shouldRetry(status int) bool {
	return status == http.StatusTooManyRequests ||
		status >= http.StatusInternalServerError
}

func retryReason(err error, resp *http.Response) string {
	if err != nil {
		return "network"
	}

	if resp.StatusCode == http.StatusTooManyRequests {
		return "429"
	}

	return "5xx"
}

func waitForRetry(ctx context.Context, delay time.Duration) error {
	timer := time.NewTimer(delay)
	defer timer.Stop()

	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
