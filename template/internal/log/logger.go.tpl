package log

import (
	"context"
	"io"
	"os"
	"strings"

	"github.com/rs/zerolog"

	"{{ .ProjectName }}/internal/config"
	"{{ .ProjectName }}/internal/contract"
	"{{ .ProjectName }}/internal/contract/constant"
)

type Level uint8

const (
	DebugLevel Level = iota
	InfoLevel
	WarnLevel
	ErrorLevel
	OffLevel
)

type Logger struct {
	logger *zerolog.Logger
	fm     *FileManager
	level  Level
}

var _ contract.Logger = (*Logger)(nil)

func parseLevel(level string) Level {
	switch strings.ToLower(strings.TrimSpace(level)) {
	case "debug":
		return DebugLevel
	case "info":
		return InfoLevel
	case "warn", "warning":
		return WarnLevel
	case "error":
		return ErrorLevel
	case "off", "none":
		return OffLevel
	default:
		return InfoLevel
	}
}

func toZerologLevel(lv Level) zerolog.Level {
	switch lv {
	case DebugLevel:
		return zerolog.DebugLevel
	case InfoLevel:
		return zerolog.InfoLevel
	case WarnLevel:
		return zerolog.WarnLevel
	case ErrorLevel:
		return zerolog.ErrorLevel
	case OffLevel:
		return zerolog.Disabled
	default:
		return zerolog.InfoLevel
	}
}

// NewLogger initializes a Logger from config.
// When log_file is set, logs are written to a daily rotated file.
// Otherwise logs are written to stdout with a console-friendly format.
func NewLogger(cnf *config.Config) *Logger {
	lv := parseLevel(cnf.App.LogLevel)
	zLevel := toZerologLevel(lv)

	var w io.Writer
	var fm *FileManager

	logFile := strings.TrimSpace(cnf.App.LogFile)
	if logFile != "" {
		fm = NewFileManager(logFile)
		w = fm
	} else {
		w = zerolog.ConsoleWriter{Out: os.Stdout, TimeFormat: "2006-01-02 15:04:05"}
	}

	zLogger := zerolog.New(w).
		Level(zLevel).
		With().
		Timestamp().
		Logger()

	return &Logger{
		logger: &zLogger,
		fm:     fm,
		level:  lv,
	}
}

func (l *Logger) addCtxFields(ctx context.Context, e *zerolog.Event) *zerolog.Event {
	if ctx == nil {
		return e
	}
	if reqID, ok := ctx.Value(constant.CtxKeyRequestID).(string); ok && reqID != "" {
		e.Str("request_id", reqID)
	}
	if uri, ok := ctx.Value(constant.CtxKeyURI).(string); ok && uri != "" {
		e.Str("uri", uri)
	}
	return e
}

func (l *Logger) Debug(ctx context.Context, msg string) {
	if l.level > DebugLevel {
		return
	}
	l.addCtxFields(ctx, l.logger.Debug()).Msg(msg)
}

func (l *Logger) Debugf(ctx context.Context, msg string, args ...interface{}) {
	if l.level > DebugLevel {
		return
	}
	l.addCtxFields(ctx, l.logger.Debug()).Msgf(msg, args...)
}

func (l *Logger) Info(ctx context.Context, msg string) {
	if l.level > InfoLevel {
		return
	}
	l.addCtxFields(ctx, l.logger.Info()).Msg(msg)
}

func (l *Logger) Infof(ctx context.Context, msg string, args ...interface{}) {
	if l.level > InfoLevel {
		return
	}
	l.addCtxFields(ctx, l.logger.Info()).Msgf(msg, args...)
}

func (l *Logger) Warn(ctx context.Context, msg string) {
	if l.level > WarnLevel {
		return
	}
	l.addCtxFields(ctx, l.logger.Warn()).Msg(msg)
}

func (l *Logger) Warnf(ctx context.Context, msg string, args ...interface{}) {
	if l.level > WarnLevel {
		return
	}
	l.addCtxFields(ctx, l.logger.Warn()).Msgf(msg, args...)
}

func (l *Logger) Error(ctx context.Context, msg string) {
	if l.level > ErrorLevel {
		return
	}
	l.addCtxFields(ctx, l.logger.Error()).Msg(msg)
}

func (l *Logger) Errorf(ctx context.Context, msg string, args ...interface{}) {
	if l.level > ErrorLevel {
		return
	}
	l.addCtxFields(ctx, l.logger.Error()).Msgf(msg, args...)
}

func (l *Logger) Close() error {
	if l.fm != nil {
		return l.fm.Close()
	}
	return nil
}
