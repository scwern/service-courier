package order

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestGetOrdersRetriesTooManyRequestsThenSucceeds(t *testing.T) {
	var attempts atomic.Int32
	var receivedPath atomic.Value

	orderServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		receivedPath.Store(r.URL.Path)

		if attempts.Add(1) == 1 {
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[{"order_id":"order-1","status":"created","created_at":"2026-06-22T12:00:00Z"}]`))
	}))
	defer orderServer.Close()

	gateway := NewGateway(orderServer.URL)

	orders, err := gateway.GetOrders(context.Background(), time.Time{})
	if err != nil {
		t.Fatalf("expected successful response after retry, got %v", err)
	}

	if got := attempts.Load(); got != 2 {
		t.Fatalf("expected 2 attempts, got %d", got)
	}

	if got := receivedPath.Load(); got != ordersPath {
		t.Fatalf("expected path %s, got %v", ordersPath, got)
	}

	if len(orders) != 1 || orders[0].OrderID != "order-1" {
		t.Fatalf("unexpected orders response: %+v", orders)
	}
}

func TestGetOrderRetriesServerErrorThenSucceeds(t *testing.T) {
	var attempts atomic.Int32

	orderServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if attempts.Add(1) == 1 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"order_id":"order-1","status":"created","created_at":"2026-06-22T12:00:00Z"}`))
	}))
	defer orderServer.Close()

	gateway := NewGateway(orderServer.URL)

	order, err := gateway.GetOrder(context.Background(), "order-1")
	if err != nil {
		t.Fatalf("expected successful response after retry, got %v", err)
	}

	if got := attempts.Load(); got != 2 {
		t.Fatalf("expected 2 attempts, got %d", got)
	}

	if order.OrderID != "order-1" {
		t.Fatalf("expected order-1, got %s", order.OrderID)
	}
}

func TestGetOrderStopsAfterMaximumAttempts(t *testing.T) {
	var attempts atomic.Int32

	orderServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		attempts.Add(1)
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer orderServer.Close()

	gateway := NewGateway(orderServer.URL)

	_, err := gateway.GetOrder(context.Background(), "order-1")
	if err == nil {
		t.Fatal("expected error after maximum attempts")
	}

	if got := attempts.Load(); got != maxAttempts {
		t.Fatalf("expected %d attempts, got %d", maxAttempts, got)
	}
}

func TestGetOrderDoesNotRetryNotFound(t *testing.T) {
	var attempts atomic.Int32

	orderServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		attempts.Add(1)
		w.WriteHeader(http.StatusNotFound)
	}))
	defer orderServer.Close()

	gateway := NewGateway(orderServer.URL)

	_, err := gateway.GetOrder(context.Background(), "missing-order")
	if err == nil {
		t.Fatal("expected not found error")
	}

	if got := attempts.Load(); got != 1 {
		t.Fatalf("expected 1 attempt for non-retryable status, got %d", got)
	}
}

func TestGetOrderRetriesNetworkErrorThenSucceeds(t *testing.T) {
	var attempts atomic.Int32

	gateway := NewGateway("http://service-order")
	gateway.client = &http.Client{
		Transport: roundTripFunc(func(_ *http.Request) (*http.Response, error) {
			if attempts.Add(1) == 1 {
				return nil, errors.New("temporary network error")
			}

			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     make(http.Header),
				Body: io.NopCloser(strings.NewReader(
					`{"order_id":"order-1","status":"created","created_at":"2026-06-22T12:00:00Z"}`,
				)),
			}, nil
		}),
	}

	order, err := gateway.GetOrder(context.Background(), "order-1")
	if err != nil {
		t.Fatalf("expected successful response after network retry, got %v", err)
	}

	if got := attempts.Load(); got != 2 {
		t.Fatalf("expected 2 attempts, got %d", got)
	}

	if order.OrderID != "order-1" {
		t.Fatalf("expected order-1, got %s", order.OrderID)
	}
}

func TestGetOrderStopsRetryWhenContextIsCancelled(t *testing.T) {
	var attempts atomic.Int32

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	orderServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		attempts.Add(1)
		cancel()
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer orderServer.Close()

	gateway := NewGateway(orderServer.URL)

	_, err := gateway.GetOrder(ctx, "order-1")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context canceled, got %v", err)
	}

	if got := attempts.Load(); got != 1 {
		t.Fatalf("expected retry wait to be cancelled after first attempt, got %d attempts", got)
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}
