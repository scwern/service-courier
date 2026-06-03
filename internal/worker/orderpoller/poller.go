package orderpoller

import (
	"context"
	"log"
	"time"
)

type Syncer interface {
	SyncNewOrders(ctx context.Context) error
}

type Poller struct {
	syncer   Syncer
	interval time.Duration
}

func New(syncer Syncer, interval time.Duration) *Poller {
	return &Poller{
		syncer:   syncer,
		interval: interval,
	}
}

func (p *Poller) Run(ctx context.Context) {
	ticker := time.NewTicker(p.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			if err := p.syncer.SyncNewOrders(ctx); err != nil {
				log.Printf("order sync error: %v", err)
			}
		case <-ctx.Done():
			return
		}
	}
}
