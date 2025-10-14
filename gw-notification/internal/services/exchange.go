package services

import (
	"context"
	"gw-notification/internal/models"
	"gw-notification/internal/storages"
	"gw-notification/pkg/clients/kafka"
	"gw-notification/pkg/logger"
	"time"

	"github.com/goccy/go-json"
	"github.com/rs/zerolog"
)

const (
	module   = "exchange_notificator"
	reqIdKey = "X-Request-ID"
)

type ExchangeNotificator interface {
	Execute(ctx context.Context)
}

type exchangeNotificator struct {
	messages <-chan kafka.Message
	log      zerolog.Logger
	repo     storages.ExchangeRepository
}

func NewExchangeNotificator(messages <-chan kafka.Message, repo storages.ExchangeRepository) ExchangeNotificator {
	return &exchangeNotificator{messages: messages, log: logger.WithModule(logger.GetLogger(), module), repo: repo}
}

func (n *exchangeNotificator) Execute(ctx context.Context) {
	n.log.Info().Msgf("executing started at %v", time.Now())
	for message := range n.messages {
		reqID := string(message.Key())
		var changeBalance models.ChangeBalance
		if err := json.Unmarshal(message.Message(), &changeBalance); err != nil {
			n.log.Warn().Err(err).Msg("unmarshall error")
			continue
		}
		n.repo.AddExchangeRecord(ctx, changeBalance)
		n.log.Trace().Str(reqIdKey, reqID).Msg("succesfully saved to storage")
	}
	n.log.Info().Msgf("executing stopped at %v, chanel has been close", time.Now())
}
