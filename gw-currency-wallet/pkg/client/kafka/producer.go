package kafka

import (
	"context"
	"errors"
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
	cfg    ProducerConfig
	writer *kafka.Writer
	datas  <-chan Message
	log    zerolog.Logger
}

func NewProducer(cfg ProducerConfig, datas <-chan Message) Producer {
	return &producer{cfg: cfg, datas: datas, log: logger.WithModule(logger.GetLogger(), module)}
}

func (p *producer) Producing(ctx context.Context) {
	defer p.closeProducer()
	conn, err := kafka.Dial("tcp", p.cfg.Brokers[0])
	if err != nil {
		p.log.Fatal().Err(err).Msg("failed to connect to kafka")
	}
	defer conn.Close()
	err = conn.CreateTopics(kafka.TopicConfig{
		Topic:             p.cfg.Topic,
		NumPartitions:     p.cfg.Partitions,
		ReplicationFactor: p.cfg.ReplicationFactor,
	})
	if err != nil {
		if errors.Is(err, kafka.TopicAlreadyExists) {
			p.log.Debug().Msg("topic already exists")
		} else {
			p.log.Fatal().Err(err).Msg("failed to create topic")
		}
	}
	p.writer = kafka.NewWriter(kafka.WriterConfig{
		Brokers: p.cfg.Brokers,
		Topic:   p.cfg.Topic,
	})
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
