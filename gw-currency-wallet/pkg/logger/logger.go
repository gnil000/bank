package logger

import (
	"io"
	"os"
	"sync"
	"time"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/pkgerrors"
	"gopkg.in/natefinch/lumberjack.v2"
)

var (
	once       sync.Once
	mainLogger zerolog.Logger
)

func SetupLogger(cfg LoggerConfig) {
	once.Do(func() {
		zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
		zerolog.ErrorStackMarshaler = pkgerrors.MarshalStack
		//zerolog.SetGlobalLevel(cfg.Level)

		var output io.Writer = zerolog.ConsoleWriter{
			Out:        os.Stdout,
			TimeFormat: time.RFC3339,
		}

		if cfg.ToFile {
			fileLogger := &lumberjack.Logger{
				Filename:   "gw-currency-wallet.log",
				MaxSize:    5,
				MaxBackups: 10,
				MaxAge:     14,
				Compress:   true,
			}
			output = zerolog.MultiLevelWriter(os.Stderr, fileLogger)
		}
		mainLogger = zerolog.New(output).Level(cfg.Level).With().Timestamp().Caller().Int("pid", os.Getpid()).Logger()
	})
}

func GetLogger() zerolog.Logger {
	return mainLogger
}

func WithModule(base zerolog.Logger, module string) zerolog.Logger {
	return base.With().Str("module", module).Logger()
}

func ErrorWithStack(base zerolog.Logger, err error, msg string) {
	base.Error().
		Stack().
		Err(err).
		Msg(msg)
}

func FatalWithStack(base zerolog.Logger, err error, msg string) {
	base.Fatal().
		Stack().
		Err(err).
		Msg(msg)
}
