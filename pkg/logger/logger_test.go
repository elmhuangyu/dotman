package logger

import (
	"bytes"
	"os"
	"testing"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewNoColorHasNoANSI(t *testing.T) {
	var buf bytes.Buffer
	l := New(&buf, true)
	l.Info().Msg("hello")
	assert.Contains(t, buf.String(), "hello")
	assert.NotContains(t, buf.String(), "\x1b[")
}

func TestNewColorHasANSI(t *testing.T) {
	var buf bytes.Buffer
	l := New(&buf, false)
	l.Info().Msg("hello")
	assert.Contains(t, buf.String(), "\x1b[")
}

func TestColorEnabled(t *testing.T) {
	f, err := os.Create(t.TempDir() + "/out")
	require.NoError(t, err)
	t.Cleanup(func() { _ = f.Close() })

	t.Run("regular file is not a tty", func(t *testing.T) {
		assert.False(t, colorEnabled(f))
	})
	t.Run("NO_COLOR disables", func(t *testing.T) {
		t.Setenv("NO_COLOR", "1")
		assert.False(t, colorEnabled(f))
	})
}

func TestSetDebugModeAndGetLogger(t *testing.T) {
	prevLevel := zerolog.GlobalLevel()
	t.Cleanup(func() { zerolog.SetGlobalLevel(prevLevel) })

	SetDebugMode()
	assert.Equal(t, zerolog.DebugLevel, zerolog.GlobalLevel())

	l := GetLogger()
	assert.NotNil(t, l)
}
