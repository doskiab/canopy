package lib

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGetLogLevel(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected int32
	}{
		{"debug", "debug", DebugLevel},
		{"Debug uppercase", "Debug", DebugLevel},
		{"info", "info", InfoLevel},
		{"Info uppercase", "Info", InfoLevel},
		{"warn", "warning", WarnLevel},
		{"Warn uppercase", "Warn", WarnLevel},
		{"error", "error", ErrorLevel},
		{"Error uppercase", "Error", ErrorLevel},
		{"unknown defaults to debug", "unknown", DebugLevel},
		{"empty defaults to debug", "", DebugLevel},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := &MainConfig{LogLevel: tt.input}
			require.Equal(t, tt.expected, m.GetLogLevel())
		})
	}
}

func TestBlockTimeMS(t *testing.T) {
	c := DefaultConsensusConfig()
	expected := c.NewHeightTimeoutMs +
		c.ElectionTimeoutMS +
		c.ElectionVoteTimeoutMS +
		c.ProposeTimeoutMS +
		c.ProposeVoteTimeoutMS +
		c.PrecommitTimeoutMS +
		c.PrecommitVoteTimeoutMS +
		c.CommitTimeoutMS
	require.Equal(t, expected, c.BlockTimeMS())
	require.Greater(t, c.BlockTimeMS(), 0)
}

func TestBlockTimeMSZero(t *testing.T) {
	c := ConsensusConfig{}
	require.Equal(t, 0, c.BlockTimeMS())
}

func TestConfigWriteAndReadFromFile(t *testing.T) {
	dir := t.TempDir()
	fp := filepath.Join(dir, "config.json")

	original := DefaultConfig()
	require.NoError(t, original.WriteToFile(fp))

	loaded, err := NewConfigFromFile(fp)
	require.NoError(t, err)
	require.Equal(t, original.RPCConfig, loaded.RPCConfig)
	require.Equal(t, original.ConsensusConfig, loaded.ConsensusConfig)
	require.Equal(t, original.MempoolConfig, loaded.MempoolConfig)
	require.Equal(t, original.MetricsConfig, loaded.MetricsConfig)
}

func TestNewConfigFromFileMissing(t *testing.T) {
	_, err := NewConfigFromFile("/nonexistent/path/config.json")
	require.Error(t, err)
}

func TestNewConfigFromFileInvalidJSON(t *testing.T) {
	dir := t.TempDir()
	fp := filepath.Join(dir, "bad.json")
	require.NoError(t, os.WriteFile(fp, []byte("{invalid json"), 0644))

	_, err := NewConfigFromFile(fp)
	require.Error(t, err)
}

func TestConfigWriteToFileInvalidPath(t *testing.T) {
	c := DefaultConfig()
	err := c.WriteToFile("/nonexistent/dir/config.json")
	require.Error(t, err)
}
