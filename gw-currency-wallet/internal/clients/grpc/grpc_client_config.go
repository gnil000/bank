package clients

type GrpcClientConfig struct {
	Port int32  `yaml:"port"`
	Host string `yaml:"host"`
}
