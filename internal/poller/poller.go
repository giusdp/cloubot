package poller

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"github.com/giusdp/cloubot/internal/arr"
)

type Source interface {
	Queue(ctx context.Context) ([]arr.QueueItem, error)
}

type Publisher interface {
	Put(ctx context.Context, key string, value []byte) error
}

type Poller struct {
	source   Source
	pub      Publisher
	key      string
	interval time.Duration
	logger   *slog.Logger
}

func New(source Source, pub Publisher, key string, interval time.Duration, logger *slog.Logger) *Poller {
	return &Poller{source: source, pub: pub, key: key, interval: interval, logger: logger.With("key", key)}
}

func (p *Poller) Run(ctx context.Context) error {
	ticker := time.NewTicker(p.interval)
	defer ticker.Stop()

	var last []byte
	for {
		last = p.poll(ctx, last)
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
		}
	}
}

func (p *Poller) poll(ctx context.Context, last []byte) []byte {
	items, err := p.source.Queue(ctx)
	if err != nil {
		if ctx.Err() == nil {
			p.logger.Error("fetch queue failed", "err", err)
		}
		return last
	}

	data, err := json.Marshal(items)
	if err != nil {
		p.logger.Error("encode queue failed", "err", err)
		return last
	}
	if bytes.Equal(data, last) {
		return last
	}

	if err := p.pub.Put(ctx, p.key, data); err != nil {
		if ctx.Err() == nil {
			p.logger.Error("publish queue failed", "err", err)
		}
		return last
	}
	p.logger.Debug("queue published", "items", len(items))
	return data
}
