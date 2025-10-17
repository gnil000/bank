package kafka

import "time"

type ProducerConfig struct {
	ShutdownTimeout   time.Duration `yaml:"shutdown_timeout"`
	Brokers           []string      `yaml:"brokers"`
	Topic             string        `yaml:"topic"`
	Partitions        int           `yaml:"partitions"`
	ReplicationFactor int           `yaml:"replication_factor"`
}
