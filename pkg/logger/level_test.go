package logger

import (
	"testing"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
)

func TestSetLogLevel(t *testing.T) {
	old := zerolog.GlobalLevel()
	t.Cleanup(func() { zerolog.SetGlobalLevel(old) })

	for in, want := range map[string]zerolog.Level{
		"debug":   zerolog.DebugLevel,
		"ERROR":   zerolog.ErrorLevel,
		"":        zerolog.InfoLevel,
		"invalid": zerolog.InfoLevel,
	} {
		SetLogLevel(in)
		assert.Equal(t, want, zerolog.GlobalLevel(), "input %q", in)
	}
}
