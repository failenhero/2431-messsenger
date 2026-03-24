package push

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

type mockSender struct {
	sent    []sentPush
	sendErr error
}

type sentPush struct {
	token    string
	platform string
	payload  []byte
}

func (m *mockSender) Send(ctx context.Context, pushToken, platform string, payload []byte) error {
	if m.sendErr != nil {
		return m.sendErr
	}
	m.sent = append(m.sent, sentPush{token: pushToken, platform: platform, payload: payload})
	return nil
}

func TestDryRunSender(t *testing.T) {
	sender := &DryRunSender{}
	err := sender.Send(context.Background(), "token123", "android", []byte(`{"type":"sync"}`))
	assert.NoError(t, err)
}

func TestMockSender_TracksCalls(t *testing.T) {
	sender := &mockSender{}
	err := sender.Send(context.Background(), "token456", "ios", []byte(`{"type":"sync"}`))
	assert.NoError(t, err)
	assert.Len(t, sender.sent, 1)
	assert.Equal(t, "token456", sender.sent[0].token)
	assert.Equal(t, "ios", sender.sent[0].platform)
}
