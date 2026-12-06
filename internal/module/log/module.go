package log

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/octetworks/particle"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"

	"github.com/octetworks/smsc/sdk"
)

const Name = "log"

type Format string

func (f Format) String() string {
	return string(f)
}

const (
	FormatJSON Format = "json"
	FormatText Format = "text"
)

type TimeFormat string

func (f TimeFormat) String() string {
	return string(f)
}

const (
	TimeFormatUnix        TimeFormat = "unix"
	TimeFormatUnixMs      TimeFormat = "unix_ms"
	TimeFormatUnixMicro   TimeFormat = "unix_us"
	TimeFormatUnixNano    TimeFormat = "unix_ns"
	TimeFormatRFC3339     TimeFormat = "rfc3339"
	TimeFormatRFC3339Nano TimeFormat = "rfc3339_nano"
)

var timeFormatMapping = map[TimeFormat]string{
	TimeFormatUnix:        zerolog.TimeFormatUnix,
	TimeFormatUnixMs:      zerolog.TimeFormatUnixMs,
	TimeFormatUnixMicro:   zerolog.TimeFormatUnixMicro,
	TimeFormatUnixNano:    zerolog.TimeFormatUnixNano,
	TimeFormatRFC3339:     time.RFC3339,
	TimeFormatRFC3339Nano: time.RFC3339Nano,
}

type Module struct{}

func New() *Module {
	return &Module{}
}

func (m *Module) Name() string {
	return Name
}

func (m *Module) formatMessage(args []any) string {
	if len(args) == 0 {
		return ""
	}

	format, ok := args[0].(string)
	if !ok {
		return fmt.Sprint(args...)
	}

	if len(args) == 1 {
		return format
	}

	if values, ok := args[1].([]any); ok {
		return fmt.Sprintf(format, values...)
	}

	return fmt.Sprintf(format, args[1:]...)
}

func (m *Module) setLevelFunc() particle.HostFunc {
	return func(args ...any) ([]any, error) {
		if len(args) < 1 {
			return []any{fmt.Errorf("%s: SetLevel expects a string", Name)}, nil
		}

		level, ok := args[0].(string)
		if !ok {
			return []any{fmt.Errorf("%s: log level must be a string, got %T", Name, args[0])}, nil
		}

		parsed, err := zerolog.ParseLevel(level)
		if err != nil {
			return []any{err}, nil
		}

		log.Logger = log.Logger.Level(parsed)

		return []any{nil}, nil
	}
}

func (m *Module) setFormatFunc() particle.HostFunc {
	return func(args ...any) ([]any, error) {
		if len(args) < 1 {
			return []any{fmt.Errorf("%s: SetFormat expects a string", Name)}, nil
		}

		format, ok := args[0].(string)
		if !ok {
			return []any{fmt.Errorf("%s: log format must be a string, got %T", Name, args[0])}, nil
		}

		switch Format(format) {
		case FormatJSON:
			log.Logger = log.Logger.Output(os.Stdout)
		case FormatText:
			writer := zerolog.ConsoleWriter{
				Out:     os.Stdout,
				NoColor: true,
			}

			writer.FormatTimestamp = func(value any) string {
				if timestamp, ok := value.(time.Time); ok {
					return timestamp.Format(zerolog.TimeFieldFormat)
				}

				return fmt.Sprint(value)
			}

			log.Logger = log.Logger.Output(writer)
		default:
			return []any{fmt.Errorf("%s: unknown log format %s", Name, format)}, nil
		}

		return []any{nil}, nil
	}
}

func (m *Module) setTimeFormatFunc() particle.HostFunc {
	return func(args ...any) ([]any, error) {
		if len(args) < 1 {
			return []any{fmt.Errorf("%s: SetTimeFormat expects a string", Name)}, nil
		}

		format, ok := args[0].(string)
		if !ok {
			return []any{fmt.Errorf("%s: log time format must be a string, got %T", Name, args[0])}, nil
		}

		timeFormat := TimeFormat(format)
		mapped, ok := timeFormatMapping[timeFormat]
		if !ok {
			return []any{fmt.Errorf("%s: unknown time format %s", Name, format)}, nil
		}

		zerolog.TimeFieldFormat = mapped

		return []any{nil}, nil
	}
}

func (m *Module) logFunc(level zerolog.Level) particle.HostFunc {
	return func(args ...any) ([]any, error) {
		log.Logger.WithLevel(level).Msg(m.formatMessage(args))

		return nil, nil
	}
}

func (m *Module) Lookup(name string) (any, bool) {
	switch name {
	case "LevelTrace":
		return "trace", true
	case "LevelDebug":
		return "debug", true
	case "LevelInfo":
		return "info", true
	case "LevelWarn":
		return "warn", true
	case "LevelError":
		return "error", true
	case "FormatJSON":
		return FormatJSON.String(), true
	case "FormatText":
		return FormatText.String(), true
	case "TimeFormatUnix":
		return TimeFormatUnix.String(), true
	case "TimeFormatUnixMs":
		return TimeFormatUnixMs.String(), true
	case "TimeFormatUnixMicro":
		return TimeFormatUnixMicro.String(), true
	case "TimeFormatUnixNano":
		return TimeFormatUnixNano.String(), true
	case "TimeFormatRFC3339":
		return TimeFormatRFC3339.String(), true
	case "TimeFormatRFC3339Nano":
		return TimeFormatRFC3339Nano.String(), true
	case "SetLevel":
		return m.setLevelFunc(), true
	case "SetFormat":
		return m.setFormatFunc(), true
	case "SetTimeFormat":
		return m.setTimeFormatFunc(), true
	case "Trace":
		return m.logFunc(zerolog.TraceLevel), true
	case "Debug":
		return m.logFunc(zerolog.DebugLevel), true
	case "Info":
		return m.logFunc(zerolog.InfoLevel), true
	case "Warn":
		return m.logFunc(zerolog.WarnLevel), true
	case "Error":
		return m.logFunc(zerolog.ErrorLevel), true
	default:
		return nil, false
	}
}

func init() {
	sdk.Register(Name, func(ctx context.Context) sdk.Module {
		return New()
	})
}
