package push

import (
	"context"
	"log/slog"
)

type Sender interface {
	Send(ctx context.Context, pushToken string, platform string, payload []byte) error
}

type DryRunSender struct{}

func (s *DryRunSender) Send(ctx context.Context, pushToken, platform string, payload []byte) error {
	slog.Info("push: dry run", "token", pushToken, "platform", platform, "payload", string(payload))
	return nil
}
