package kafka

import (
	"context"
	"gw-notification/pkg/logger"
	"io"
	"strconv"
	"time"

	"github.com/rs/zerolog"
	"github.com/segmentio/kafka-go"
)

const (
	module = "kafka_consumer"
)

type Consumer interface {
	GetChanel() <-chan Message
	Start(ctx context.Context)
	Stop(ctx context.Context)
	GetShutdownTimeout() time.Duration
}

type consumer struct {
	datas chan Message
	log   zerolog.Logger
	cfg   ConsumerConfig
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

func NewConsumer(cfg ConsumerConfig) Consumer {
	return &consumer{datas: make(chan Message, cfg.ChanelSize), log: logger.WithModule(logger.GetLogger(), module), cfg: cfg}
}

func (c *consumer) GetChanel() <-chan Message {
	return c.datas
}

func (c *consumer) Start(ctx context.Context) {
	conn, err := kafka.Dial("tcp", c.cfg.Brokers[0])
	if err != nil {
		c.log.Fatal().Err(err).Msg("failed to connect to kafka")
	}
	defer conn.Close()
	partitions, err := conn.ReadPartitions(c.cfg.Topic)
	if err != nil {
		c.log.Fatal().Err(err).Msg("failed to get partitions")
	}
	for _, p := range partitions {
		go c.consumePartition(ctx, p.ID)
	}
	c.log.Info().Msg("succesfully start consuming")
}

func (c *consumer) Stop(ctx context.Context) {
	<-ctx.Done()
	c.log.Info().Msg("context canceled")
	close(c.datas)
	c.log.Info().Msg("kafka consumer has been stopped")
}

func (c *consumer) GetShutdownTimeout() time.Duration {
	return c.cfg.ShutdownTimeout
}

// SR: тут могут быть дедлоки возможно или паники, потому что я пишу в канал, который я могла уже закрыть в Stop
// в случае если контекст закрытия произошёл раньше, чем контекст, который закрывает ридеры
// не знаю стоит ли мне давать сюда WaitGroup чтобы убедиться что все завершили работу? засорять будет как будто
func (c *consumer) consumePartition(ctx context.Context, partition int) {
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:     c.cfg.Brokers,
		Topic:       c.cfg.Topic,
		GroupID:     c.cfg.GroupID,
		StartOffset: c.cfg.StartOffset,
	})
	defer reader.Close()
	for {
		m, err := reader.ReadMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				c.log.Warn().Err(err).Msg("context done, stopping partition reader")
				return
			}
			if err == io.EOF {
				c.log.Warn().Err(err).Msg("reader has been closed, stopping partition reader")
				return
			}
			c.log.Warn().Err(err).Int("partition", partition).Msg("read error")
			time.Sleep(time.Second)
			continue
		}
		c.datas <- &ConsumedMessage{key: m.Key, message: m.Value}
		c.log.Trace().Str("topic", m.Topic).Str("partition", strconv.Itoa(m.Partition)).Str("key", string(m.Key)).Str("msg", string(m.Value)).Msg("received message")
	}
}
