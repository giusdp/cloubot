package broker

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/nats-io/nats-server/v2/server"
	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

const (
	bucket = "cloubot"

	RadarrQueueKey = "radarr.queue"
)

type Broker struct {
	ns       *server.Server
	nc       *nats.Conn
	kv       jetstream.KeyValue
	storeDir string
}

func New(ctx context.Context) (b *Broker, err error) {
	// JetStream insists on a store directory even when every bucket lives in memory.
	storeDir, err := os.MkdirTemp("", "cloubot-nats-")
	if err != nil {
		return nil, fmt.Errorf("create store dir: %w", err)
	}
	b = &Broker{storeDir: storeDir}
	defer func() {
		if err != nil {
			err = errors.Join(err, b.Close())
			b = nil
		}
	}()

	b.ns, err = server.NewServer(&server.Options{
		DontListen: true,
		JetStream:  true,
		StoreDir:   storeDir,
		NoLog:      true,
		NoSigs:     true,
	})
	if err != nil {
		return b, fmt.Errorf("create nats server: %w", err)
	}
	b.ns.Start()
	if !b.ns.ReadyForConnections(5 * time.Second) {
		return b, errors.New("nats server not ready")
	}

	b.nc, err = nats.Connect(b.ns.ClientURL(), nats.InProcessServer(b.ns))
	if err != nil {
		return b, fmt.Errorf("connect to nats: %w", err)
	}

	js, err := jetstream.New(b.nc)
	if err != nil {
		return b, fmt.Errorf("jetstream: %w", err)
	}

	b.kv, err = js.CreateKeyValue(ctx, jetstream.KeyValueConfig{
		Bucket:  bucket,
		History: 1,
		Storage: jetstream.MemoryStorage,
	})
	if err != nil {
		return b, fmt.Errorf("create kv bucket: %w", err)
	}

	return b, nil
}

func (b *Broker) Put(ctx context.Context, key string, value []byte) error {
	if _, err := b.kv.Put(ctx, key, value); err != nil {
		return fmt.Errorf("put %q: %w", key, err)
	}
	return nil
}

func (b *Broker) Watch(ctx context.Context, key string) (<-chan []byte, error) {
	w, err := b.kv.Watch(ctx, key, jetstream.IgnoreDeletes())
	if err != nil {
		return nil, fmt.Errorf("watch %q: %w", key, err)
	}

	out := make(chan []byte)
	go func() {
		defer close(out)
		defer func() { _ = w.Stop() }()
		for {
			select {
			case <-ctx.Done():
				return
			case entry, ok := <-w.Updates():
				if !ok {
					return
				}
				// A nil entry marks the end of the initial snapshot.
				if entry == nil {
					continue
				}
				select {
				case out <- entry.Value():
				case <-ctx.Done():
					return
				}
			}
		}
	}()
	return out, nil
}

func (b *Broker) Close() error {
	if b.nc != nil {
		b.nc.Close()
	}
	if b.ns != nil {
		b.ns.Shutdown()
		b.ns.WaitForShutdown()
	}
	return os.RemoveAll(b.storeDir)
}
