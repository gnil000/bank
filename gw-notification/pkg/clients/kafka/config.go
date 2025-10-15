package kafka

import (
	"time"
)

type ConsumerConfig struct {
	ShutdownTimeout time.Duration `yaml:"shutdown_timeout"`
	Brokers         []string      `yaml:"brokers"`
	GroupID         string        `yaml:"group_id"`
	Topic           string        `yaml:"topic"`
	StartOffset     int64         `yaml:"start_offset"`
	ChanelSize      int           `yaml:"chanel_size"`
}
