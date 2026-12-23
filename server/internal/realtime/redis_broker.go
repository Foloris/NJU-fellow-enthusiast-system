package realtime

import (
	"context"
	"log/slog"
	"time"

	"github.com/redis/go-redis/v9"
)

// DefaultChannel is the Redis Pub/Sub channel used for cross-instance
// WebSocket fan-out.
const DefaultChannel = "campus:ws:events"

// RedisBroker implements Broker with Redis Pub/Sub. It logs subscription
// failures and reconnects with a short backoff until the context is cancelled.
type RedisBroker struct {
	client  *redis.Client
	channel string
}

func NewRedisBroker(addr, password string, db int) *RedisBroker {
	return NewRedisBrokerChannel(addr, password, db, DefaultChannel)
}

func NewRedisBrokerChannel(addr, password string, db int, channel string) *RedisBroker {
	if channel == "" {
		channel = DefaultChannel
	}
	return &RedisBroker{
		client: redis.NewClient(&redis.Options{
			Addr:         addr,
			Password:     password,
			DB:           db,
			DialTimeout:  2 * time.Second,
			ReadTimeout:  5 * time.Second,
			WriteTimeout: 2 * time.Second,
		}),
		channel: channel,
	}
}

func (b *RedisBroker) Publish(ctx context.Context, payload []byte) error {
	return b.client.Publish(ctx, b.channel, payload).Err()
}

func (b *RedisBroker) Subscribe(ctx context.Context, handler func(payload []byte)) error {
	for {
		if ctx.Err() != nil {
			return nil
		}
		pubsub := b.client.Subscribe(ctx, b.channel)
		if _, err := pubsub.Receive(ctx); err != nil {
			_ = pubsub.Close()
			if ctx.Err() != nil {
				return nil
			}
			slog.Warn("realtime: redis subscribe failed; retrying", "channel", b.channel, "error", err)
			if !waitReconnect(ctx) {
				return nil
			}
			continue
		}
		slog.Info("realtime: subscribed to redis channel", "channel", b.channel)
		messages := pubsub.Channel()
		disconnected := false
		for !disconnected {
			select {
			case <-ctx.Done():
				_ = pubsub.Close()
				return nil
			case msg, ok := <-messages:
				if !ok {
					disconnected = true
					break
				}
				if msg != nil && len(msg.Payload) > 0 {
					handler([]byte(msg.Payload))
				}
			}
		}
		_ = pubsub.Close()
		if ctx.Err() != nil {
			return nil
		}
		slog.Warn("realtime: redis subscription lost; reconnecting", "channel", b.channel)
		if !waitReconnect(ctx) {
			return nil
		}
	}
}

func waitReconnect(ctx context.Context) bool {
	timer := time.NewTimer(time.Second)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}

func (b *RedisBroker) Close() error {
	return b.client.Close()
}
