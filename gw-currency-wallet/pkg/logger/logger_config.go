package logger

import "github.com/rs/zerolog"

type LoggerConfig struct {
	Level     zerolog.Level `yaml:"level"`
	Pretty    bool          `yaml:"pretty"`
	ToConsole bool          `yaml:"enable_console"`
	ToFile    bool          `yaml:"enable_file"`
	FilePath  string        `yaml:"path_to_file"`
}
