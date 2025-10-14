package kafka

import (
	"context"
	"gw-notification/pkg/logger"
	"strconv"
	"time"

	"github.com/rs/zerolog"
	"github.com/segmentio/kafka-go"
)

const (
	module = "kafka_consumer"
)

type Consumer interface {
	Consume(ctx context.Context)
	GetChanel() <-chan Message
}

type consumer struct {
	reader *kafka.Reader
	datas  chan Message
	log    zerolog.Logger
}

type ConsumedMessage struct {
	key     []byte
	message []byte
}

func (m *ConsumedMessage) Key() []byte {
	return m.key
}

func (m *ConsumedMessage) Message() []byte {
	return m.message
}

func NewConsumer(cfg kafka.ReaderConfig, sizeChan int) Consumer {
	return &consumer{reader: kafka.NewReader(cfg), datas: make(chan Message, sizeChan), log: logger.WithModule(logger.GetLogger(), module)}
}

func (c *consumer) GetChanel() <-chan Message {
	return c.datas
}

func (c *consumer) Consume(ctx context.Context) {
	defer func() {
		close(c.datas)
		if err := c.reader.Close(); err != nil {
			c.log.Error().Err(err).Msg("error closing reader")
		}
	}()
	for {
		m, err := c.reader.FetchMessage(ctx)
		if err != nil {
			select {
			case <-ctx.Done():
				c.log.Warn().Msg("context done")
				return
			default:
				time.Sleep(1 * time.Second)
				continue
			}
		}
		c.log.Trace().Str("topic", m.Topic).Str("partition", strconv.Itoa(m.Partition)).Str("key", string(m.Key)).Msg("received message")
		if err := c.reader.CommitMessages(ctx, m); err != nil {
			c.log.Warn().Err(err).Msg("failed to commit message")
		}
		c.datas <- &ConsumedMessage{key: m.Key, message: m.Value}
	}
}
