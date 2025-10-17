package notification

import (
	"context"
	"gw-currency-wallet/internal/models"
	"gw-currency-wallet/pkg/client/kafka"

	"github.com/stretchr/testify/mock"
)

type NotificatorMock struct {
	mock.Mock
	buffer chan kafka.Message
}

// Close implements Notificator.
func (n *NotificatorMock) Close(ctx context.Context) {
}

// GetChanel implements Notificator.
func (n *NotificatorMock) GetChanel() <-chan kafka.Message {
	return n.buffer
}

// Notificate implements Notificator.
func (n *NotificatorMock) Notificate(ctx context.Context, changeBalance models.ChangeBalance) {
	n.buffer <- &message{changeBalance}
}

func NewNotificatorMock(chanSize int) *NotificatorMock {
	return &NotificatorMock{buffer: make(chan kafka.Message, chanSize)}
}
