package config

import (
	_ "embed"
	"errors"
	"gw-currency-wallet/internal/httpserver"
	"gw-currency-wallet/internal/jwt"
	"gw-currency-wallet/pkg/client/postgresql"
	"gw-currency-wallet/pkg/logger"
	"log"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

const (
	envWalletDB = "PG_WALLET"
)

type Config struct {
	App      string                  `yaml:"app"`
	Stack    string                  `yaml:"stack"`
	Version  string                  `yaml:"version"`
	Database DB                      `yaml:"db"`
	Server   httpserver.ServerConfig `yaml:"server"`
	Logging  logger.LoggerConfig     `yaml:"logging"`
	Security jwt.JwtConfig           `yaml:"security"`
}

type DB struct {
	WalletDB postgresql.ConnectionConfig `yaml:"walletDB"`
}

// SELF-REVIEW (SR): по template проекту правильно держать файл config.go в internal
// но держать config.yaml в internal мне кажется странным
// поэтому тут некрасивый эмбед путь
var (
	//go:embed ..\..\config.yaml
	file    string
	decoder = yaml.NewDecoder(strings.NewReader(file))
)

func GetConfig() Config {
	var config Config
	if err := decoder.Decode(&config); err != nil {
		log.Fatal("Config decoding error", err)
	}
	if envVal, exist := os.LookupEnv(envWalletDB); exist {
		log.Println("Found database in env")
		config.Database.WalletDB.ConnectionString = envVal
	}
	if err := validate(config); err != nil {
		log.Fatal("Invalid configuration", err)
	}
	return config
}

func validate(cfg Config) error {
	switch {
	case cfg.Database.WalletDB.ConnectionString == "":
		return errors.New("wallet db connection string is empty")
	case cfg.Server.Port == 0:
		return errors.New("server port is empty")
	default:
		return nil
	}
}
