package logger

import (
	"os"

	"github.com/sirupsen/logrus"
)

// Global instance for legacy support or main.go usage
var Log *logrus.Logger

// FieldLogger interface allows us to switch implementations or mock it
type Logger interface {
	logrus.FieldLogger
}

func InitLogger(level string) *logrus.Logger {
	l := logrus.New()
	l.SetFormatter(&logrus.JSONFormatter{
		TimestampFormat: "2006-01-02T15:04:05.000Z07:00",
	})
	l.SetOutput(os.Stdout)

	lvl, err := logrus.ParseLevel(level)
	if err != nil {
		l.Warnf("Invalid log level '%s', defaulting to info", level)
		lvl = logrus.InfoLevel
	}
	l.SetLevel(lvl)

	// Set global for backward compatibility if needed, but return the instance
	Log = l
	return l
}
