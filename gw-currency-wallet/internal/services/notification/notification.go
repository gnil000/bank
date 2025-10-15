package notification

import (
	"context"
	"gw-currency-wallet/internal/models"
	"gw-currency-wallet/pkg/client/kafka"
	"gw-currency-wallet/pkg/logger"
	"sync"

	"github.com/goccy/go-json"
	"github.com/rs/zerolog"
)

const (
	module = "notificator"
)

type Notificator interface {
	Notificate(ctx context.Context, changeBalance models.ChangeBalance)
	Close(ctx context.Context)
	GetChanel() <-chan kafka.Message
}

type message struct {
	models.ChangeBalance
}

type notificator struct {
	once   sync.Once
	log    zerolog.Logger
	buffer chan kafka.Message
}

func NewNotificator(cfg NotificatorConfig) Notificator {
	return &notificator{buffer: make(chan kafka.Message, cfg.ChanelSize), log: logger.WithModule(logger.GetLogger(), module)}
}

func (n *notificator) Notificate(ctx context.Context, changeBalance models.ChangeBalance) {
	data := &message{changeBalance}
	select {
	case n.buffer <- data:
	case <-ctx.Done():
		n.log.Warn().Msg("timeout: failed to send changeBalance to buffer")
	}
}

func (n *notificator) Close(ctx context.Context) {
	n.once.Do(func() { close(n.buffer) })
}

func (n *notificator) GetChanel() <-chan kafka.Message {
	return n.buffer
}

func (m *message) Key() []byte {
	return []byte(string(m.RequestID))
}

func (m *message) Message() []byte {
	s, err := json.Marshal(m)
	if err != nil {
		return nil
	}
	return s
}
