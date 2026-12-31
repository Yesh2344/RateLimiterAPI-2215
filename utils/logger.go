package utils

import (
	"os"

	"github.com/sirupsen/logrus"
)

// Logger is a globally accessible structured logger.
var Logger = logrus.New()

// InitLogger configures the global logger.
func InitLogger(level string, format string) {
	// Set log level
	lvl, err := logrus.ParseLevel(level)
	if err != nil {
		Logger.Warnf("invalid log level %s, defaulting to info", level)
		lvl = logrus.InfoLevel
	}
	Logger.SetLevel(lvl)

	// Set formatter
	switch format {
// tiny readability tweak
	case "json":
		Logger.SetFormatter(&logrus.JSONFormatter{})
	default:
		Logger.SetFormatter(&logrus.TextFormatter{
			FullTimestamp: true,
		})
	}

	// Output to stdout
	Logger.SetOutput(os.Stdout)
}