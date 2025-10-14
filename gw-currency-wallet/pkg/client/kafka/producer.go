package kafka

import (
	"context"
	"gw-currency-wallet/pkg/logger"
	"time"

	"github.com/rs/zerolog"
	"github.com/segmentio/kafka-go"
)

const (
	module = "kafka_producer"
)

type Producer interface {
	Producing(ctx context.Context)
}

type producer struct {
	writer *kafka.Writer
	datas  <-chan Message
	log    zerolog.Logger
}

func NewProducer(cfg kafka.WriterConfig, datas <-chan Message) Producer {
	return &producer{writer: kafka.NewWriter(cfg), datas: datas, log: logger.WithModule(logger.GetLogger(), module)}
}

func (p *producer) Producing(ctx context.Context) {
	defer p.closeProducer()
	for {
		select {
		case <-ctx.Done():
			p.log.Warn().Msg("context done")
			return
		case data, ok := <-p.datas:
			if !ok {
				p.log.Info().Msg("chanel closed")
				return
			}
			p.produce(ctx, data.Key(), data.Message())
		}
	}
}

func (p *producer) produce(ctx context.Context, key, message []byte) {
	msg := kafka.Message{
		Key:   key,
		Value: message,
		Time:  time.Now(),
	}
	err := p.writer.WriteMessages(ctx, msg)
	if err != nil {
		p.log.Warn().Err(err).Msg("error produce message")
		return
	}
	p.log.Trace().Str("key", string(msg.Key)).Msg("message succesfully produced")
}

func (p *producer) closeProducer() {
	if err := p.writer.Close(); err != nil {
		p.log.Error().Err(err).Msg("producer closed with error")
	}
}
