package logger

import "github.com/rs/zerolog"

// SetLogLevel sets the global log level, falling back to info when the value is empty or invalid.
func SetLogLevel(logLevelStr string) {
	level, err := zerolog.ParseLevel(logLevelStr)
	// "" parses to NoLevel without error, which would silence even error logs.
	if err != nil || level == zerolog.NoLevel {
		level = zerolog.InfoLevel
	}
	zerolog.SetGlobalLevel(level)
}
