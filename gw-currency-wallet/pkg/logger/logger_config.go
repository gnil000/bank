package logger

import "github.com/rs/zerolog"

type LoggerConfig struct {
	Level     zerolog.Level
	Pretty    bool
	ToConsole bool
	ToFile    bool
	FilePath  string
}
