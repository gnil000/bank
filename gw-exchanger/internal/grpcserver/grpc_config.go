package grpcserver

import "time"

type GrpcServerConfig struct {
	Port            int32         `yaml:"port"`
	ShutdownTimeout time.Duration `yaml:"shutdown_timeout"`
}
