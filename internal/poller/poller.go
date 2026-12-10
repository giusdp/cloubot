package poller

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"github.com/giusdp/cloubot/internal/arr"
)

type Publisher interface {
	Put(ctx context.Context, key string, value []byte) error
}

type Poller struct {
	source   arr.Source
	feeds    []arr.Feed
	pub      Publisher
	interval time.Duration
	logger   *slog.Logger
}

func New(source arr.Source, pub Publisher, interval time.Duration, logger *slog.Logger) *Poller {
	return &Poller{source: source, feeds: source.Feeds(), pub: pub, interval: interval, logger: logger}
}

func (p *Poller) Run(ctx context.Context) error {
	ticker := time.NewTicker(p.interval)
	defer ticker.Stop()

	last := make(map[string][]byte)
	for {
		p.poll(ctx, last)
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
		}
	}
}

func (p *Poller) poll(ctx context.Context, last map[string][]byte) {
	queues, err := p.source.Queues(ctx)
	if err != nil {
		if ctx.Err() == nil {
			p.logger.Error("fetch queue failed", "err", err)
		}
		return
	}

	for _, feed := range p.feeds {
		key, items := feed.Name, queues[feed.Name]
		if items == nil {
			items = []arr.QueueItem{}
		}
		data, err := json.Marshal(items)
		if err != nil {
			p.logger.Error("encode queue failed", "key", key, "err", err)
			continue
		}
		if bytes.Equal(data, last[key]) {
			continue
		}
		if err := p.pub.Put(ctx, key, data); err != nil {
			if ctx.Err() == nil {
				p.logger.Error("publish queue failed", "key", key, "err", err)
			}
			continue
		}
		p.logger.Debug("queue published", "key", key, "items", len(items))
		last[key] = data
	}

	for _, items := range queues {
		if len(items) > 0 {
			if err := p.source.Refresh(ctx); err != nil && ctx.Err() == nil {
				p.logger.Warn("refresh downloads failed", "err", err)
			}
			return
		}
	}
}
