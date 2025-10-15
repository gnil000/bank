package kafka

import (
	"time"

	"github.com/segmentio/kafka-go"
)

type ConsumerConfig struct {
	ShutdownTimeout time.Duration `yaml:"shutdown_timeout"`
	kafka.ReaderConfig
}
