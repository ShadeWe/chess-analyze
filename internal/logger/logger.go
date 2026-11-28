package logger

import (
	"os"

	"github.com/rs/zerolog"
)

func New() zerolog.Logger {

	consoleWriter := zerolog.ConsoleWriter{
		Out:        os.Stderr,
		TimeFormat: "15:04:05",
	}

	return zerolog.New(consoleWriter).
		With().
		Timestamp().
		Logger()

}
