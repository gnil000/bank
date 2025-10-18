package config

import (
	_ "embed"
	"errors"
	"fmt"
	"gw-notification/pkg/clients/kafka"
	"gw-notification/pkg/clients/mongo"
	"gw-notification/pkg/logger"
	"log"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

const (
	envExchangeDB = "MONGO_EXCHANGE_DB"
)

type Config struct {
	App      string               `yaml:"app"`
	Stack    string               `yaml:"stack"`
	Version  string               `yaml:"version"`
	WalletDB mongo.MongoConfig    `yaml:"walletDB"`
	Logging  logger.LoggerConfig  `yaml:"logging"`
	Consumer kafka.ConsumerConfig `yaml:"consumer"`
}

// SELF-REVIEW (SR): по template проекту правильно держать файл config.go в internal
// но держать config.yaml в internal мне кажется странным
// поэтому тут некрасивый эмбед путь
var (
	//go:embed config.yaml
	file    string
	decoder = yaml.NewDecoder(strings.NewReader(file))
)

func GetConfig() Config {
	var config Config
	if err := decoder.Decode(&config); err != nil {
		log.Fatal("Config decoding error", err)
	}
	if envVal, exist := os.LookupEnv(envExchangeDB); exist {
		log.Println("Found database in env")
		config.WalletDB.Url = envVal
	}
	if err := validate(config); err != nil {
		log.Fatal("Invalid configuration", err)
	}
	return config
}

func validate(cfg Config) error {
	fmt.Println(cfg.WalletDB.Url)
	switch {
	case cfg.WalletDB.Url == "":
		return errors.New("wallet db connection string is empty")
	default:
		return nil
	}
}
