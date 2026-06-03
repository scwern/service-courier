package expireddelivery

import (
	"context"
	"log"
	"time"
)

type DeliveryReleaser interface {
	ReleaseExpiredDeliveries(ctx context.Context) (int64, error)
}

type Worker struct {
	delivery DeliveryReleaser
	interval time.Duration
}

func New(delivery DeliveryReleaser, interval time.Duration) *Worker {
	return &Worker{
		delivery: delivery,
		interval: interval,
	}
}

func (w *Worker) Run(ctx context.Context) {
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			released, err := w.delivery.ReleaseExpiredDeliveries(ctx)
			if err != nil {
				log.Printf("release expired deliveries error: %v", err)
				continue
			}
			if released > 0 {
				log.Printf("released expired couriers: %d", released)
			}
		case <-ctx.Done():
			return
		}
	}
}
