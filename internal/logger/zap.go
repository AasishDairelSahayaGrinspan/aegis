package logger

import (
	"fmt"
	"os"
	"strings"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// Options configures the Zap-backed Logger. It is intentionally decoupled from
// the config package: the composition root translates application configuration
// into these options, so logger has no dependency on config.
type Options struct {
	// Level is the minimum level to emit: "debug", "info", "warn", "error".
	Level string
	// Encoding selects the output format: "console" (human, colored) or "json".
	Encoding string
	// OutputPaths are sinks for log entries. "stdout"/"stderr" are recognized
	// by Zap; any other value is treated as a file path. Defaults to stderr.
	OutputPaths []string
	// Development enables caller/stacktrace-friendly defaults and colored
	// level encoding for console output.
	Development bool
}

// DefaultOptions returns sensible production-leaning defaults: info level,
// console encoding, stderr sink.
func DefaultOptions() Options {
	return Options{
		Level:       "info",
		Encoding:    "console",
		OutputPaths: []string{"stderr"},
		Development: false,
	}
}

// zapLogger adapts *zap.Logger to the Logger interface.
type zapLogger struct {
	z *zap.Logger
}

// New constructs a Zap-backed Logger from the given options. It returns an
// error only for genuinely invalid configuration (e.g. an unwritable file
// sink); an empty/zero Options value is valid and falls back to defaults.
func New(opts Options) (Logger, error) {
	if opts.Level == "" {
		opts.Level = "info"
	}
	if opts.Encoding == "" {
		opts.Encoding = "console"
	}
	if len(opts.OutputPaths) == 0 {
		opts.OutputPaths = []string{"stderr"}
	}

	level, err := parseLevel(opts.Level)
	if err != nil {
		return nil, err
	}

	encCfg := zapcore.EncoderConfig{
		TimeKey:        "ts",
		LevelKey:       "level",
		NameKey:        "logger",
		CallerKey:      "caller",
		MessageKey:     "msg",
		StacktraceKey:  "stacktrace",
		LineEnding:     zapcore.DefaultLineEnding,
		EncodeTime:     zapcore.ISO8601TimeEncoder,
		EncodeDuration: zapcore.StringDurationEncoder,
		EncodeCaller:   zapcore.ShortCallerEncoder,
		EncodeLevel:    zapcore.CapitalLevelEncoder,
	}
	if opts.Encoding == "console" {
		encCfg.EncodeLevel = zapcore.CapitalColorLevelEncoder
	}

	cfg := zap.Config{
		Level:             zap.NewAtomicLevelAt(level),
		Development:       opts.Development,
		Encoding:          opts.Encoding,
		EncoderConfig:     encCfg,
		OutputPaths:       opts.OutputPaths,
		ErrorOutputPaths:  []string{"stderr"},
		DisableCaller:     false,
		DisableStacktrace: !opts.Development,
	}

	z, err := cfg.Build(zap.AddCallerSkip(1))
	if err != nil {
		return nil, fmt.Errorf("logger: build zap: %w", err)
	}
	return &zapLogger{z: z}, nil
}

// MustNew is like New but panics on error. Use only at process startup where a
// logging failure should abort the program.
func MustNew(opts Options) Logger {
	l, err := New(opts)
	if err != nil {
		fmt.Fprintf(os.Stderr, "fatal: cannot initialize logger: %v\n", err)
		os.Exit(1)
	}
	return l
}

func parseLevel(s string) (zapcore.Level, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "debug":
		return zapcore.DebugLevel, nil
	case "info":
		return zapcore.InfoLevel, nil
	case "warn", "warning":
		return zapcore.WarnLevel, nil
	case "error":
		return zapcore.ErrorLevel, nil
	default:
		return zapcore.InfoLevel, fmt.Errorf("logger: unknown level %q", s)
	}
}

func (l *zapLogger) Debug(msg string, fields ...Field) { l.z.Debug(msg, convert(fields)...) }
func (l *zapLogger) Info(msg string, fields ...Field)  { l.z.Info(msg, convert(fields)...) }
func (l *zapLogger) Warn(msg string, fields ...Field)  { l.z.Warn(msg, convert(fields)...) }
func (l *zapLogger) Error(msg string, fields ...Field) { l.z.Error(msg, convert(fields)...) }

func (l *zapLogger) With(fields ...Field) Logger {
	return &zapLogger{z: l.z.With(convert(fields)...)}
}

func (l *zapLogger) Named(name string) Logger {
	return &zapLogger{z: l.z.Named(name)}
}

func (l *zapLogger) Sync() error {
	// Syncing stderr/stdout on some platforms returns a benign error; the
	// caller may choose to ignore it. We surface it for completeness.
	return l.z.Sync()
}

// convert maps our transport-neutral Fields onto zap.Field values. Errors are
// special-cased so they render with Zap's error encoding.
func convert(fields []Field) []zap.Field {
	if len(fields) == 0 {
		return nil
	}
	out := make([]zap.Field, 0, len(fields))
	for _, f := range fields {
		switch v := f.Value.(type) {
		case error:
			if f.Key == "error" {
				out = append(out, zap.Error(v))
			} else {
				out = append(out, zap.NamedError(f.Key, v))
			}
		case string:
			out = append(out, zap.String(f.Key, v))
		case int:
			out = append(out, zap.Int(f.Key, v))
		case int64:
			out = append(out, zap.Int64(f.Key, v))
		case bool:
			out = append(out, zap.Bool(f.Key, v))
		default:
			out = append(out, zap.Any(f.Key, f.Value))
		}
	}
	return out
}
