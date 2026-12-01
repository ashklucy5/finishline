package config

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

type Options struct {
	DataDir  string
	LogLevel string
}

type Config struct {
	DataDir  string
	LogLevel slog.Level
}

func Load(options Options) (Config, error) {
	dataDir := strings.TrimSpace(options.DataDir)

	if dataDir == "" {
		dataDir = strings.TrimSpace(
			os.Getenv("FINISHLINE_DATA_DIR"),
		)
	}

	if dataDir == "" {
		var err error

		dataDir, err = defaultDataDir()
		if err != nil {
			return Config{}, fmt.Errorf(
				"resolve application data directory: %w",
				err,
			)
		}
	}

	absoluteDataDir, err := filepath.Abs(dataDir)
	if err != nil {
		return Config{}, fmt.Errorf(
			"resolve absolute data directory: %w",
			err,
		)
	}

	logLevelValue := options.LogLevel

	if strings.TrimSpace(logLevelValue) == "" {
		logLevelValue = os.Getenv("FINISHLINE_LOG_LEVEL")
	}

	logLevel, err := parseLogLevel(logLevelValue)
	if err != nil {
		return Config{}, err
	}

	return Config{
		DataDir:  filepath.Clean(absoluteDataDir),
		LogLevel: logLevel,
	}, nil
}

func defaultDataDir() (string, error) {
	switch runtime.GOOS {
	case "windows":
		root := strings.TrimSpace(
			os.Getenv("LOCALAPPDATA"),
		)

		if root == "" {
			var err error

			root, err = os.UserConfigDir()
			if err != nil {
				return "", err
			}
		}

		return filepath.Join(root, "FINISHLINE"), nil

	case "darwin":
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}

		return filepath.Join(
			home,
			"Library",
			"Application Support",
			"FINISHLINE",
		), nil

	case "android":
		return "", errors.New(
			"Android host must provide its private data directory",
		)

	default:
		root := strings.TrimSpace(
			os.Getenv("XDG_DATA_HOME"),
		)

		if root == "" {
			home, err := os.UserHomeDir()
			if err != nil {
				return "", err
			}

			root = filepath.Join(
				home,
				".local",
				"share",
			)
		}

		return filepath.Join(root, "finishline"), nil
	}
}

func parseLogLevel(value string) (slog.Level, error) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "", "info":
		return slog.LevelInfo, nil

	case "debug":
		return slog.LevelDebug, nil

	case "warn", "warning":
		return slog.LevelWarn, nil

	case "error":
		return slog.LevelError, nil

	default:
		return 0, fmt.Errorf(
			"invalid FINISHLINE_LOG_LEVEL: %q",
			value,
		)
	}
}
