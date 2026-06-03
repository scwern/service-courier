package order

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"service-courier/internal/model"
	"strings"
	"time"
)

const (
	ordersPath = "/public/api/v1/orders"
	orderPath  = "/public/api/v1/order"
)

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

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, requestURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")

	resp, err := g.client.Do(req)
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

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, requestURL, nil)
	if err != nil {
		return model.Order{}, err
	}
	req.Header.Set("Accept", "application/json")

	resp, err := g.client.Do(req)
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
