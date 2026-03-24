package events

import (
	"context"

	"github.com/redis/go-redis/v9"
)

type Subscriber struct {
	client *redis.Client
}

func NewSubscriber(client *redis.Client) *Subscriber {
	return &Subscriber{client: client}
}

func (s *Subscriber) Subscribe(ctx context.Context, channel string) (<-chan *redis.Message, func()) {
	pubsub := s.client.Subscribe(ctx, channel)
	ch := pubsub.Channel()
	cancel := func() {
		pubsub.Close()
	}
	return ch, cancel
}
