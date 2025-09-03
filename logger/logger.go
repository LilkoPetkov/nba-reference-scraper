package logger

import (
	"log/slog"
	"os"
)

var (
	Logger  *slog.Logger
	logFile *os.File
)

func init() {
	var err error
	logFile, err = os.OpenFile("app.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		panic(err)
	}

	Logger = slog.New(slog.NewJSONHandler(logFile, nil))
}

func Close() error {
	if logFile != nil {
		return logFile.Close()
	}
	return nil
}
